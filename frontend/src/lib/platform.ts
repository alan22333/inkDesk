import { System } from "@wailsio/runtime";

export type Platform = "mac" | "windows" | "linux" | "other";

/** Fallback classification from the user agent when the Wails runtime info is missing. */
export function platformFromUA(ua: string): Platform {
  if (/Windows/i.test(ua)) return "windows";
  if (/Mac/i.test(ua)) return "mac";
  if (/Linux/i.test(ua)) return "linux";
  return "other";
}

export function detectPlatform(): Platform {
  try {
    if (System.IsWindows()) return "windows";
    if (System.IsLinux()) return "linux";
    if (System.IsMac()) return "mac";
  } catch {
    // Runtime not injected (browser preview / tests): use the UA.
  }
  return platformFromUA(typeof navigator !== "undefined" ? navigator.userAgent : "");
}

/** Marks <html data-platform="..."> so CSS can adapt window chrome per OS. */
export function applyPlatform(): Platform {
  const p = detectPlatform();
  if (typeof document !== "undefined") {
    document.documentElement.dataset.platform = p;
  }
  return p;
}
