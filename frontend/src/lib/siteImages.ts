import * as ImageService from "../../bindings/github.com/alan22333/inkdesk/internal/service/imageservice";

const cache = new Map<string, Promise<string | null>>();

/**
 * Reads a site-relative image as a data URL for the editor preview. Missing
 * or non-image paths resolve to null so the renderer keeps the broken-image
 * placeholder, and results are cached for the session.
 */
export function resolveSiteImage(src: string): Promise<string | null> {
  let pending = cache.get(src);
  if (!pending) {
    pending = ImageService.ReadImage(src)
      .then((dataUrl) => (dataUrl ? dataUrl : null))
      .catch(() => null);
    cache.set(src, pending);
  }
  return pending;
}
