/**
 * Whether an image source in Markdown should be read through the backend.
 * Site-relative ("/images/...") and post-relative ("./pic.png", "pic.png")
 * paths only resolve on the deployed blog; absolute URLs with a scheme
 * (https:, data:, ...) and protocol-relative ones already work in WebView.
 */
export function shouldResolveImageSrc(src: string): boolean {
  const s = src.trim();
  if (!s || s.startsWith("#") || s.startsWith("//")) return false;
  if (/^[a-zA-Z][a-zA-Z0-9+.-]*:/.test(s)) return false;
  return true;
}
