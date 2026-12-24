import * as ImageService from "../../bindings/github.com/alan22333/inkdesk/internal/service/imageservice";

const cache = new Map<string, Promise<string | null>>();

/**
 * Reads a site- or post-relative image as a data URL for the editor preview.
 * Missing or non-image paths resolve to null so the renderer keeps the
 * broken-image placeholder, and results are cached for the session.
 * `postPath` is the site-relative path of the post being previewed; relative
 * references are resolved next to it and in its Hexo asset folder.
 */
export function resolveSiteImage(src: string, postPath?: string): Promise<string | null> {
  const key = `${postPath ?? ""}\n${src}`;
  let pending = cache.get(key);
  if (!pending) {
    const call = postPath
      ? ImageService.ReadImageFrom(postPath, src)
      : ImageService.ReadImage(src);
    pending = call.then((dataUrl) => (dataUrl ? dataUrl : null)).catch(() => null);
    cache.set(key, pending);
  }
  return pending;
}
