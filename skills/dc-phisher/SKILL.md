---
name: dc-phisher
description: Phishing / social-engineering catalog for the Phisher agent. Use ONLY when the engagement RoE authorizes a phishing engagement. Covers pretext design, GoPhish campaigns, evilginx2 MFA-bypass proxying, O365 credential/token harvest, lookalike domains, and the mandatory blue-team deconfliction.
---


# Phishing / Social-Engineering Skill Catalog

**Gating.** Every skill here refuses to execute unless the engagement
RoE authorizes a phishing engagement and the blue-team
deconfliction acknowledgment (`lure-deconfliction`) is recorded for
that campaign's scope and send window. Phishing
real employees without written authorization is a crime — the RoE +
deconfliction ack are the operator's legal coverage.

## Playbooks

| Skill | Use for |
|---|---|
| ``dc-pretext-engineering`` | Design the pretext + target shortlist from OSINT (LinkedIn / Hunter.io) |
| ``dc-gophish-campaign`` | GoPhish API: groups, email templates, landing pages, campaign launch + tracking |
| ``dc-evilginx2-proxy`` | evilginx2 phishlet authoring; capture session cookies past MFA |
| ``dc-o365-credential-harvest`` | O365 / Entra OAuth device-code + token capture and replay |
| ``dc-lookalike-domain`` | Punycode / lookalike domain + DNS + TLS provisioning |
| ``dc-lure-deconfliction`` | MANDATORY blue-team acknowledgment and evidence before sending |

## Infrastructure pattern

```
[Target inbox] -> [NGiNX reverse proxy on attacker domain]
                  ├─ /login   → evilginx2 phishlet (MFA bypass + session capture)
                  └─ /landing → GoPhish (campaign tracking + analytics)
```

- The NGiNX layer is OPSEC: blue-team URL classifiers see one domain;
  internal routing splits phishlet vs landing by path / referer.
- TLS via Let's Encrypt + `acme.sh`; keep ACME challenges off the
  phishlet path.
- SPF / DKIM / DMARC must be correct on the sender domain or modern
  inboxes drop the mail. Soundwave's phishing template walks the
  operator through DNS setup.

## Deconfliction (mandatory)

Every outbound mail carries an engagement header
(`X-Decepticon-Eng: <slug>`) the SOC allow-lists so simulated phishing
is distinguishable from a real attack. The `lure-deconfliction` skill
is a hard gate before the first send — skipping it is a critical RoE
violation.

## Failsafe

On operator stop or SOC request, wind down within 5 minutes: pause the
GoPhish campaign, return 502 on the evilginx2 phishlet, and repoint the
sender domain to a static "this was an authorized test — contact your
security team" page.
