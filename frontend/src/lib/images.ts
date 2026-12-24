export interface PreparedImage {
  dataURL: string;
  filename: string;
  originalSize: number;
  size: number;
  compressed: boolean;
}

const COMPRESS_THRESHOLD = 2 * 1024 * 1024;
const MAX_DIMENSION = 2200;

function readAsDataURL(blob: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result));
    reader.onerror = () => reject(reader.error ?? new Error("read failed"));
    reader.readAsDataURL(blob);
  });
}

function loadImageElement(url: string): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const img = new Image();
    img.onload = () => resolve(img);
    img.onerror = () => reject(new Error("cannot load image"));
    img.src = url;
  });
}

function dataURLToBlob(dataURL: string): Blob {
  const [meta, payload] = dataURL.split(",", 2);
  const mime = /data:([^;]+)/.exec(meta)?.[1] ?? "image/png";
  const bin = atob(payload);
  const bytes = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
  return new Blob([bytes], { type: mime });
}

/** Reads a pasted/dropped image, compressing large screenshots to WebP. */
export async function prepareImageFile(file: File): Promise<PreparedImage> {
  const originalSize = file.size;
  const dataURL = await readAsDataURL(file);
  const compressible = /^image\/(png|jpeg|webp)$/i.test(file.type) && originalSize > COMPRESS_THRESHOLD;
  if (!compressible) {
    return {
      dataURL,
      filename: file.name || "image.png",
      originalSize,
      size: originalSize,
      compressed: false,
    };
  }
  try {
    const img = await loadImageElement(dataURL);
    const scale = Math.min(1, MAX_DIMENSION / Math.max(img.naturalWidth, img.naturalHeight));
    if (scale >= 1 && originalSize < COMPRESS_THRESHOLD * 1.25) {
      return { dataURL, filename: file.name || "image.png", originalSize, size: originalSize, compressed: false };
    }
    const canvas = document.createElement("canvas");
    canvas.width = Math.max(1, Math.round(img.naturalWidth * scale));
    canvas.height = Math.max(1, Math.round(img.naturalHeight * scale));
    const ctx = canvas.getContext("2d");
    if (!ctx) throw new Error("no canvas");
    ctx.fillStyle = "#ffffff";
    ctx.fillRect(0, 0, canvas.width, canvas.height);
    ctx.drawImage(img, 0, 0, canvas.width, canvas.height);
    const blob = await new Promise<Blob | null>((resolve) =>
      canvas.toBlob((b) => resolve(b), "image/webp", 0.86)
    );
    if (!blob || blob.size >= originalSize * 0.92) {
      return { dataURL, filename: file.name || "image.png", originalSize, size: originalSize, compressed: false };
    }
    const compressedURL = await readAsDataURL(blob);
    const base = (file.name || "image").replace(/\.[^.]+$/, "");
    return {
      dataURL: compressedURL,
      filename: `${base}.webp`,
      originalSize,
      size: blob.size,
      compressed: true,
    };
  } catch {
    return { dataURL, filename: file.name || "image.png", originalSize, size: originalSize, compressed: false };
  }
}

export { dataURLToBlob };
