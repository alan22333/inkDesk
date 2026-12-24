import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { ImageOff, LoaderCircle, Trash2 } from "lucide-react";
import * as ImageService from "../../bindings/github.com/alan22333/inkdesk/internal/service/imageservice";
import type { LocalImage } from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import { showError } from "../actions";
import { btn } from "../lib/ui";
import { useApp } from "../store";
import { ErrorBox } from "./ErrorBox";
import { Modal } from "./Modal";
import type { ErrorInfo } from "../lib/errors";

export function ImageLibraryDialog({
  onClose,
  onPick,
}: {
  onClose: () => void;
  onPick: (image: LocalImage) => void;
}) {
  const { t } = useTranslation();
  const toast = useApp((s) => s.toast);
  const [images, setImages] = useState<LocalImage[] | null>(null);
  const [thumbs, setThumbs] = useState<Record<string, string>>({});
  const [err, setErr] = useState<ErrorInfo | null>(null);
  const [cleaning, setCleaning] = useState(false);

  const load = useCallback(async () => {
    try {
      const list = (await ImageService.LocalImages()) ?? [];
      setImages(list);
      setErr(null);
      for (const im of list.slice(0, 120)) {
        if (!im.url || thumbs[im.url]) continue;
        void ImageService.ReadImage(im.url)
          .then((data) => setThumbs((prev) => ({ ...prev, [im.url]: data })))
          .catch(() => {});
      }
    } catch (e) {
      setErr({ code: "", message: String(e), hint: "" });
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const unused = (images ?? []).filter((im) => im.unused);

  const cleanUnused = async () => {
    if (cleaning || unused.length === 0) return;
    setCleaning(true);
    try {
      const n = await ImageService.DeleteLocalImages(unused.map((im) => im.path));
      toast("info", t("image.cleaned", { n }));
      setThumbs({});
      await load();
    } catch (e) {
      showError(e);
    } finally {
      setCleaning(false);
    }
  };

  return (
    <Modal title={t("image.libraryTitle")} onClose={onClose} width={700}>
      <div className="flex flex-wrap items-center gap-2">
        <p className="min-w-0 flex-1 text-[12px] leading-relaxed text-muted">{t("image.libraryDesc")}</p>
        <button
          type="button"
          className={`${btn} px-2.5 py-1 text-[12px]`}
          disabled={cleaning || unused.length === 0}
          title={t("image.cleanUnusedHint")}
          onClick={() => void cleanUnused()}
        >
          {cleaning ? (
            <LoaderCircle size={13} className="animate-spin" />
          ) : (
            <Trash2 size={13} />
          )}
          {t("image.cleanUnused", { n: unused.length })}
        </button>
      </div>
      {err && <ErrorBox info={err} className="mt-3" />}
      <div className="mt-3 max-h-[420px] overflow-auto rounded-lg border border-line bg-paper p-3">
        {images === null ? (
          <div className="flex h-28 items-center justify-center gap-2 text-[12.5px] text-faint">
            <LoaderCircle size={14} className="animate-spin" />
            {t("image.libraryLoading")}
          </div>
        ) : images.length === 0 ? (
          <div className="flex h-28 flex-col items-center justify-center gap-2 text-[12.5px] text-faint">
            <ImageOff size={22} strokeWidth={1.5} />
            {t("image.libraryEmpty")}
          </div>
        ) : (
          <div className="grid grid-cols-4 gap-2">
            {images.map((im) => (
              <button
                key={im.path}
                type="button"
                className="group relative flex aspect-square flex-col items-center justify-center overflow-hidden rounded-lg border border-line bg-raised transition-colors hover:border-accent/60"
                title={im.url}
                onClick={() => onPick(im)}
              >
                {thumbs[im.url] ? (
                  <img src={thumbs[im.url]} alt={im.name} className="h-full w-full object-cover" />
                ) : (
                  <span className="px-1 text-center text-[10px] text-faint">{im.name}</span>
                )}
                {im.unused && (
                  <span className="absolute left-1 top-1 rounded bg-warn-soft px-1 py-0.5 text-[9.5px] text-warn">
                    {t("image.unused")}
                  </span>
                )}
                <span className="absolute inset-x-0 bottom-0 truncate bg-black/55 px-1.5 py-0.5 text-left text-[10px] text-white opacity-0 transition-opacity group-hover:opacity-100">
                  {im.name}
                </span>
              </button>
            ))}
          </div>
        )}
      </div>
      <div className="mt-4 flex justify-end">
        <button type="button" className={btn} onClick={onClose}>
          {t("common.close")}
        </button>
      </div>
    </Modal>
  );
}
