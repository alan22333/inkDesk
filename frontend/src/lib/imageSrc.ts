/**
 * Site-relative image paths ("/images/2026/12/pic.png") only resolve on the
 * deployed blog. In the desktop preview they must be read from the site
 * folder through the backend. Protocol-relative ("//cdn...") and absolute
 * URLs already work in the browser.
 */
export function shouldResolveImageSrc(src: string): boolean {
  return src.startsWith("/") && !src.startsWith("//");
}
