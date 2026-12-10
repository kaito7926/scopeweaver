"use client";

function legacyStorageKey(key: string): string | null {
  if (key.startsWith("scopeweaver_") || key.startsWith("scopeweaver.")) {
    return `artex${key.slice("scopeweaver".length)}`;
  }
  return null;
}

export function setLocalStorageValue(key: string, value: string) {
  try {
    window.localStorage.setItem(key, value);
    const legacy = legacyStorageKey(key);
    if (legacy) window.localStorage.removeItem(legacy);
  } catch (error) {
    if (process.env.NODE_ENV !== "production") {
      console.error("[localStorage] Failed to write value:", error);
    }
  }
}

export function getLocalStorageValue(key: string): string | null {
  try {
    const value = window.localStorage.getItem(key);
    if (value !== null) return value;
    const legacy = legacyStorageKey(key);
    return legacy ? window.localStorage.getItem(legacy) : null;
  } catch {
    return null;
  }
}
