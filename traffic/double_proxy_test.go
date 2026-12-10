package traffic

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// startRecordingProxy starts a real Traffic MITM proxy on a free loopback port
// and returns it alongside a helper HTTP client trusting its MITM CA.
func startRecordingProxy(t *testing.T) (*Traffic, *http.Client) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve port: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	tr, err := Open(t.TempDir(), addr)
	if err != nil {
		t.Fatalf("traffic.Open: %v", err)
	}
	go func() { _ = tr.Start() }()
	t.Cleanup(func() { _ = tr.Close() })

	// Wait for proxy listener and CA file.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			if _, statErr := os.Stat(tr.CACertPath()); statErr == nil {
				break
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	caPEM, err := os.ReadFile(tr.CACertPath())
	if err != nil {
		t.Fatalf("read MITM CA: %v", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		t.Fatalf("parse MITM CA")
	}
	proxyURL, err := url.Parse(tr.ProxyAddr())
	if err != nil {
		t.Fatalf("parse ProxyAddr: %v", err)
	}
	client := &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			Proxy:           http.ProxyURL(proxyURL),
			TLSClientConfig: &tls.Config{RootCAs: pool},
		},
	}
	return tr, client
}

// newTestHTTPProxy creates an in-process HTTP/HTTPS routing proxy.
// If denyConnectPort is non-empty, CONNECT to that port is rejected with 403
// (matching Squid/tinyproxy behavior that forbids CONNECT on plain HTTP ports).
// If wantAuth is non-empty ("user:pass"), Basic Proxy-Authorization is required.
func newTestHTTPProxy(t *testing.T, useTLS bool, denyConnectPort, wantAuth string) (string, *atomic.Int64) {
	t.Helper()
	var hits atomic.Int64
	checkAuth := func(r *http.Request) bool {
		if wantAuth == "" {
			return true
		}
		const prefix = "Basic "
		h := r.Header.Get("Proxy-Authorization")
		if !strings.HasPrefix(h, prefix) {
			return false
		}
		raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(h, prefix))
		return err == nil && string(raw) == wantAuth
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(r) {
			w.Header().Set("Proxy-Authenticate", `Basic realm="test"`)
			http.Error(w, "Proxy Authentication Required", http.StatusProxyAuthRequired)
			return
		}
		hits.Add(1)
		if r.Method == http.MethodConnect {
			_, port, _ := net.SplitHostPort(r.Host)
			if denyConnectPort != "" && port == denyConnectPort {
				http.Error(w, "CONNECT not allowed on this port", http.StatusForbidden)
				return
			}
			up, err := net.DialTimeout("tcp", r.Host, 3*time.Second)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadGateway)
				return
			}
			hj, ok := w.(http.Hijacker)
			if !ok {
				_ = up.Close()
				http.Error(w, "no hijack", http.StatusInternalServerError)
				return
			}
			clientConn, _, err := hj.Hijack()
			if err != nil {
				_ = up.Close()
				return
			}
			_, _ = io.WriteString(clientConn, "HTTP/1.1 200 Connection Established\r\n\r\n")
			go func() {
				_, _ = io.Copy(up, clientConn)
				_ = up.Close()
			}()
			go func() {
				_, _ = io.Copy(clientConn, up)
				_ = clientConn.Close()
			}()
			return
		}
		// Plain HTTP proxy forward.
		outReq := r.Clone(r.Context())
		outReq.RequestURI = ""
		outReq.Header.Del("Proxy-Authorization")
		outReq.Header.Del("Proxy-Connection")
		resp, err := http.DefaultTransport.RoundTrip(outReq)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		for k, vv := range resp.Header {
			for _, v := range vv {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
	})

	var srv *httptest.Server
	if useTLS {
		srv = httptest.NewTLSServer(handler)
	} else {
		srv = httptest.NewServer(handler)
	}
	t.Cleanup(srv.Close)
	return srv.URL, &hits
}

// newTestSOCKS5Proxy starts a minimal RFC 1928 SOCKS5 server.
// If wantUser != "", username/password auth (0x02) is required.
// If wantUser == "" and strictNoAuth is true, offering method 0x02 causes the
// server to pick 0x02 and reject empty credentials (reproducing servers that
// support optional auth and fail when a client spuriously advertises 0x02).
func newTestSOCKS5Proxy(t *testing.T, wantUser, wantPass string, strictNoAuth bool) (string, *atomic.Int64) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen socks5: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	var hits atomic.Int64

	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go handleSOCKS5Conn(c, wantUser, wantPass, strictNoAuth, &hits)
		}
	}()
	return ln.Addr().String(), &hits
}

func handleSOCKS5Conn(c net.Conn, wantUser, wantPass string, strictNoAuth bool, hits *atomic.Int64) {
	defer c.Close()
	br := bufio.NewReader(c)
	head := make([]byte, 2)
	if _, err := io.ReadFull(br, head); err != nil || head[0] != 5 {
		return
	}
	methods := make([]byte, int(head[1]))
	if _, err := io.ReadFull(br, methods); err != nil {
		return
	}
	hasMethod := func(m byte) bool {
		for _, v := range methods {
			if v == m {
				return true
			}
		}
		return false
	}

	if wantUser != "" {
		if !hasMethod(0x02) {
			_, _ = c.Write([]byte{5, 0xFF})
			return
		}
		_, _ = c.Write([]byte{5, 0x02})
		if !readSOCKS5UserPass(c, br, wantUser, wantPass) {
			return
		}
	} else {
		if strictNoAuth && hasMethod(0x02) {
			// Server prefers user/pass when offered; empty creds must fail.
			_, _ = c.Write([]byte{5, 0x02})
			_ = readSOCKS5UserPass(c, br, "required-user", "required-pass")
			return
		}
		if !hasMethod(0x00) {
			_, _ = c.Write([]byte{5, 0xFF})
			return
		}
		_, _ = c.Write([]byte{5, 0x00})
	}

	req := make([]byte, 4)
	if _, err := io.ReadFull(br, req); err != nil || req[0] != 5 || req[1] != 1 {
		return
	}
	var host string
	switch req[3] {
	case 1:
		ip := make([]byte, 4)
		if _, err := io.ReadFull(br, ip); err != nil {
			return
		}
		host = net.IP(ip).String()
	case 3:
		l, err := br.ReadByte()
		if err != nil {
			return
		}
		dom := make([]byte, int(l))
		if _, err := io.ReadFull(br, dom); err != nil {
			return
		}
		host = string(dom)
	case 4:
		ip := make([]byte, 16)
		if _, err := io.ReadFull(br, ip); err != nil {
			return
		}
		host = net.IP(ip).String()
	default:
		return
	}
	portBuf := make([]byte, 2)
	if _, err := io.ReadFull(br, portBuf); err != nil {
		return
	}
	port := binary.BigEndian.Uint16(portBuf)
	target := net.JoinHostPort(host, fmt.Sprintf("%d", port))

	up, err := net.DialTimeout("tcp", target, 3*time.Second)
	if err != nil {
		_, _ = c.Write([]byte{5, 5, 0, 1, 0, 0, 0, 0, 0, 0})
		return
	}
	defer up.Close()
	hits.Add(1)
	_, _ = c.Write([]byte{5, 0, 0, 1, 127, 0, 0, 1, 0, 0})

	done := make(chan struct{}, 2)
	go func() { _, _ = io.Copy(up, br); done <- struct{}{} }()
	go func() { _, _ = io.Copy(c, up); done <- struct{}{} }()
	<-done
}

func readSOCKS5UserPass(c net.Conn, br *bufio.Reader, wantUser, wantPass string) bool {
	ver, err := br.ReadByte()
	if err != nil || ver != 1 {
		return false
	}
	ulen, err := br.ReadByte()
	if err != nil {
		return false
	}
	ubuf := make([]byte, int(ulen))
	if _, err := io.ReadFull(br, ubuf); err != nil {
		return false
	}
	plen, err := br.ReadByte()
	if err != nil {
		return false
	}
	pbuf := make([]byte, int(plen))
	if _, err := io.ReadFull(br, pbuf); err != nil {
		return false
	}
	if string(ubuf) != wantUser || string(pbuf) != wantPass {
		_, _ = c.Write([]byte{1, 1})
		return false
	}
	_, _ = c.Write([]byte{1, 0})
	return true
}

func doGet(t *testing.T, client *http.Client, targetURL string) (int, string) {
	t.Helper()
	// go-mitmproxy signs leaf certs with a DNS SAN; use localhost so Go's TLS
	// client verifies the MITM CA chain cleanly against the real hostname.
	if strings.HasPrefix(targetURL, "https://127.0.0.1:") {
		targetURL = "https://localhost:" + strings.TrimPrefix(targetURL, "https://127.0.0.1:")
	}
	resp, err := client.Get(targetURL)
	if err != nil {
		t.Fatalf("GET %s failed: %v", targetURL, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestDoubleProxy_HTTPUpstream_RejectsConnectOnHTTP(t *testing.T) {
	httpTarget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "http-ok")
	}))
	t.Cleanup(httpTarget.Close)
	httpsTarget := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "https-ok")
	}))
	t.Cleanup(httpsTarget.Close)

	httpU, _ := url.Parse(httpTarget.URL)
	proxyURL, hits := newTestHTTPProxy(t, false, httpU.Port(), "")

	tr, client := startRecordingProxy(t)
	if err := tr.SetUpstreamProxy(proxyURL); err != nil {
		t.Fatalf("SetUpstreamProxy: %v", err)
	}

	if code, body := doGet(t, client, httpTarget.URL+"/plain"); code != 200 || body != "http-ok" {
		t.Fatalf("plain HTTP via HTTP upstream: code=%d body=%q, want 200 http-ok", code, body)
	}
	if code, body := doGet(t, client, httpsTarget.URL+"/tls"); code != 200 || body != "https-ok" {
		t.Fatalf("HTTPS via HTTP upstream: code=%d body=%q, want 200 https-ok", code, body)
	}
	if hits.Load() < 2 {
		t.Fatalf("upstream proxy hits = %d, want >= 2", hits.Load())
	}
	if n, err := tr.Count(); err != nil || n < 2 {
		t.Fatalf("recorded exchanges = %d (err=%v), want >= 2", n, err)
	}
}

func TestDoubleProxy_HTTPUpstream_SpecialCharAuth(t *testing.T) {
	httpTarget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "auth-http-ok")
	}))
	t.Cleanup(httpTarget.Close)
	httpsTarget := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "auth-https-ok")
	}))
	t.Cleanup(httpsTarget.Close)

	rawURL, hits := newTestHTTPProxy(t, false, "", "alice:p@ss:1")
	u, _ := url.Parse(rawURL)
	u.User = url.UserPassword("alice", "p@ss:1")

	tr, client := startRecordingProxy(t)
	if err := tr.SetUpstreamProxy(u.String()); err != nil {
		t.Fatalf("SetUpstreamProxy: %v", err)
	}
	if code, body := doGet(t, client, httpTarget.URL); code != 200 || body != "auth-http-ok" {
		t.Fatalf("HTTP auth upstream: code=%d body=%q", code, body)
	}
	if code, body := doGet(t, client, httpsTarget.URL); code != 200 || body != "auth-https-ok" {
		t.Fatalf("HTTPS auth upstream: code=%d body=%q", code, body)
	}
	if hits.Load() < 2 {
		t.Fatalf("upstream proxy hits = %d, want >= 2", hits.Load())
	}
}

func TestDoubleProxy_HTTPSUpstream(t *testing.T) {
	httpsTarget := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "via-https-proxy")
	}))
	t.Cleanup(httpsTarget.Close)

	proxyURL, hits := newTestHTTPProxy(t, true, "", "bob:s#cret")
	u, _ := url.Parse(proxyURL)
	u.User = url.UserPassword("bob", "s#cret")

	tr, client := startRecordingProxy(t)
	if err := tr.SetUpstreamProxy(u.String()); err != nil {
		t.Fatalf("SetUpstreamProxy: %v", err)
	}
	if code, body := doGet(t, client, httpsTarget.URL); code != 200 || body != "via-https-proxy" {
		t.Fatalf("HTTPS via HTTPS upstream: code=%d body=%q", code, body)
	}
	if hits.Load() < 1 {
		t.Fatalf("upstream HTTPS proxy hits = %d, want >= 1", hits.Load())
	}
}

func TestDoubleProxy_SOCKS5Upstream_NoAuthStrict(t *testing.T) {
	httpTarget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "socks5-http-ok")
	}))
	t.Cleanup(httpTarget.Close)
	httpsTarget := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "socks5-https-ok")
	}))
	t.Cleanup(httpsTarget.Close)

	addr, hits := newTestSOCKS5Proxy(t, "", "", true)
	tr, client := startRecordingProxy(t)
	if err := tr.SetUpstreamProxy("socks5://" + addr); err != nil {
		t.Fatalf("SetUpstreamProxy: %v", err)
	}
	if code, body := doGet(t, client, httpTarget.URL); code != 200 || body != "socks5-http-ok" {
		t.Fatalf("HTTP via no-auth SOCKS5: code=%d body=%q", code, body)
	}
	if code, body := doGet(t, client, httpsTarget.URL); code != 200 || body != "socks5-https-ok" {
		t.Fatalf("HTTPS via no-auth SOCKS5: code=%d body=%q", code, body)
	}
	if hits.Load() < 2 {
		t.Fatalf("SOCKS5 hits = %d, want >= 2", hits.Load())
	}
}

func TestDoubleProxy_SOCKS5Upstream_WithAuthAndSOCKS5H(t *testing.T) {
	httpsTarget := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "socks5h-auth-ok")
	}))
	t.Cleanup(httpsTarget.Close)

	addr, hits := newTestSOCKS5Proxy(t, "u1", "p@ss", false)
	tr, client := startRecordingProxy(t)
	u := &url.URL{Scheme: "socks5h", User: url.UserPassword("u1", "p@ss"), Host: addr}
	if err := tr.SetUpstreamProxy(u.String()); err != nil {
		t.Fatalf("SetUpstreamProxy(socks5h): %v", err)
	}
	if code, body := doGet(t, client, httpsTarget.URL); code != 200 || body != "socks5h-auth-ok" {
		t.Fatalf("HTTPS via socks5h auth: code=%d body=%q", code, body)
	}
	if hits.Load() < 1 {
		t.Fatalf("SOCKS5 hits = %d, want >= 1", hits.Load())
	}
}

func TestDoubleProxy_UnreachableSOCKS5_NoPanic(t *testing.T) {
	httpsTarget := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "unreachable")
	}))
	t.Cleanup(httpsTarget.Close)

	// Bind and immediately close to get an unused port.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	deadAddr := ln.Addr().String()
	_ = ln.Close()

	tr, client := startRecordingProxy(t)
	if err := tr.SetUpstreamProxy("socks5://" + deadAddr); err != nil {
		t.Fatalf("SetUpstreamProxy: %v", err)
	}
	resp, err := client.Get(httpsTarget.URL)
	if err == nil {
		_ = resp.Body.Close()
		if resp.StatusCode == 200 {
			t.Fatalf("expected error or 502 via dead SOCKS5, got 200")
		}
	}
	// Proxy must remain healthy after upstream failure (no panic / crash).
	if err := tr.SetUpstreamProxy(""); err != nil {
		t.Fatalf("clear upstream: %v", err)
	}
	if code, body := doGet(t, client, httpsTarget.URL); code != 200 || body != "unreachable" {
		t.Fatalf("proxy unhealthy after dead SOCKS5: code=%d body=%q", code, body)
	}
}

func TestDoubleProxy_TransparentPassthroughUsesUpstream(t *testing.T) {
	httpsTarget := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "passthrough-ok")
	}))
	t.Cleanup(httpsTarget.Close)

	addr, hits := newTestSOCKS5Proxy(t, "", "", true)
	tr, _ := startRecordingProxy(t)
	if err := tr.SetUpstreamProxy("socks5://" + addr); err != nil {
		t.Fatalf("SetUpstreamProxy: %v", err)
	}
	targetURL, _ := url.Parse(httpsTarget.URL)
	tr.pass.Store(targetURL.Hostname(), struct{}{})

	proxyURL, _ := url.Parse(tr.ProxyAddr())
	// In transparent passthrough mode, client sees the target's real TLS cert.
	client := &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			Proxy:           http.ProxyURL(proxyURL),
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}
	if code, body := doGet(t, client, httpsTarget.URL); code != 200 || body != "passthrough-ok" {
		t.Fatalf("passthrough via SOCKS5: code=%d body=%q", code, body)
	}
	if hits.Load() < 1 {
		t.Fatalf("passthrough bypassed upstream SOCKS5 proxy (hits=%d)", hits.Load())
	}
}

func TestDoubleProxy_HotSwapUpstream(t *testing.T) {
	httpsTarget := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "swap-ok")
	}))
	t.Cleanup(httpsTarget.Close)

	proxyA, hitsA := newTestHTTPProxy(t, false, "", "")
	proxyB, hitsB := newTestHTTPProxy(t, false, "", "")

	tr, client := startRecordingProxy(t)
	if err := tr.SetUpstreamProxy(proxyA); err != nil {
		t.Fatalf("SetUpstreamProxy(A): %v", err)
	}
	if code, _ := doGet(t, client, httpsTarget.URL+"/a"); code != 200 {
		t.Fatalf("via A: %d", code)
	}
	if hitsA.Load() != 1 || hitsB.Load() != 0 {
		t.Fatalf("after A: hitsA=%d hitsB=%d", hitsA.Load(), hitsB.Load())
	}

	if err := tr.SetUpstreamProxy(proxyB); err != nil {
		t.Fatalf("SetUpstreamProxy(B): %v", err)
	}
	// Close idle keep-alive connections so the next request opens a fresh tunnel.
	client.CloseIdleConnections()
	if code, _ := doGet(t, client, httpsTarget.URL+"/b"); code != 200 {
		t.Fatalf("via B: %d", code)
	}
	if hitsB.Load() != 1 {
		t.Fatalf("after B: hitsA=%d hitsB=%d", hitsA.Load(), hitsB.Load())
	}

	if err := tr.SetUpstreamProxy(""); err != nil {
		t.Fatalf("clear upstream: %v", err)
	}
	client.CloseIdleConnections()
	if code, _ := doGet(t, client, httpsTarget.URL+"/direct"); code != 200 {
		t.Fatalf("direct: %d", code)
	}
	if hitsA.Load() != 1 || hitsB.Load() != 1 {
		t.Fatalf("direct still hit upstream: hitsA=%d hitsB=%d", hitsA.Load(), hitsB.Load())
	}
}
