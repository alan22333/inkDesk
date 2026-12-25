import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Clipboard as ClipboardIcon, FolderOpen, Globe, LoaderCircle } from "lucide-react";
import { Clipboard } from "@wailsio/runtime";
import * as AppService from "../../bindings/github.com/alan22333/inkdesk/internal/service/appservice";
import * as PostService from "../../bindings/github.com/alan22333/inkdesk/internal/service/postservice";
import type { ImportResult, PostDetail } from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import { showError } from "../actions";
import { errorInfo, type ErrorInfo } from "../lib/errors";
import { btn, btnPrimary, input } from "../lib/ui";
import { useApp } from "../store";
import { ErrorBox } from "./ErrorBox";
import { Modal } from "./Modal";
import { Select } from "./Select";

type Tab = "url" | "folder" | "clipboard";

export function ImportDialog({
  onClose,
  onDone,
  onOpen,
}: {
  onClose: () => void;
  onDone: (detail?: PostDetail) => void;
  onOpen: (path: string) => void;
}) {
  const { t } = useTranslation();
  const toast = useApp((s) => s.toast);
  const [tab, setTab] = useState<Tab>("url");

  const [url, setUrl] = useState("");
  const [clipBusy, setClipBusy] = useState(false);
  const [clipErr, setClipErr] = useState<ErrorInfo | null>(null);
  const [clipResult, setClipResult] = useState<PostDetail | null>(null);

  const [dir, setDir] = useState("");
  const [layout, setLayout] = useState("draft");
  const [importBusy, setImportBusy] = useState(false);
  const [importErr, setImportErr] = useState<ErrorInfo | null>(null);
  const [importResult, setImportResult] = useState<ImportResult | null>(null);

  const [pasteBusy, setPasteBusy] = useState(false);
  const [pasteErr, setPasteErr] = useState<ErrorInfo | null>(null);
  const [pasteResult, setPasteResult] = useState<PostDetail | null>(null);

  const clipURL = async () => {
    if (!url.trim() || clipBusy) return;
    setClipBusy(true);
    setClipErr(null);
    setClipResult(null);
    try {
      const d = await PostService.ClipURL(url.trim());
      setClipResult(d);
      toast("info", t("import.clipDone", { path: d.path }));
      onDone(d);
    } catch (e) {
      setClipErr(errorInfo(e));
    } finally {
      setClipBusy(false);
    }
  };

  const pickFolder = async () => {
    try {
      const picked = await AppService.PickFolder();
      if (picked) setDir(picked);
    } catch (e) {
      showError(e);
    }
  };

  const importFolder = async () => {
    if (!dir || importBusy) return;
    setImportBusy(true);
    setImportErr(null);
    setImportResult(null);
    try {
      const res = await PostService.ImportMarkdown(dir, layout);
      setImportResult(res);
      toast("info", t("import.folderDone", { n: res.imported }));
      onDone();
    } catch (e) {
      setImportErr(errorInfo(e));
    } finally {
      setImportBusy(false);
    }
  };

  const importClipboard = async () => {
    if (pasteBusy) return;
    setPasteBusy(true);
    setPasteErr(null);
    setPasteResult(null);
    try {
      const text = await Clipboard.Text();
      const d = await PostService.ClipText(text ?? "");
      setPasteResult(d);
      toast("info", t("import.pasteDone", { path: d.path }));
      onDone(d);
    } catch (e) {
      setPasteErr(errorInfo(e));
    } finally {
      setPasteBusy(false);
    }
  };

  const tabBtn = (active: boolean) =>
    `inline-flex items-center gap-1.5 rounded-md px-2.5 py-1 text-[12px] transition-colors ${
      active ? "bg-accent-soft font-medium text-accent" : "text-muted hover:text-ink"
    }`;

  return (
    <Modal title={t("import.title")} onClose={onClose} width={640}>
      <div className="flex items-center gap-0.5 rounded-lg border border-line bg-paper p-0.5">
        <button type="button" className={tabBtn(tab === "url")} onClick={() => setTab("url")}>
          <Globe size={13} />
          {t("import.tabUrl")}
        </button>
        <button type="button" className={tabBtn(tab === "folder")} onClick={() => setTab("folder")}>
          <FolderOpen size={13} />
          {t("import.tabFolder")}
        </button>
        <button
          type="button"
          className={tabBtn(tab === "clipboard")}
          onClick={() => setTab("clipboard")}
        >
          <ClipboardIcon size={13} />
          {t("import.tabClipboard")}
        </button>
      </div>

      {tab === "url" && (
        <div className="mt-4 space-y-3">
          <p className="text-[12px] leading-relaxed text-muted">{t("import.urlDesc")}</p>
          <div className="flex gap-2">
            <input
              autoFocus
              value={url}
              onChange={(e) => {
                setUrl(e.target.value);
                setClipErr(null);
              }}
              onKeyDown={(e) => {
                if (e.key === "Enter") void clipURL();
              }}
              placeholder="https://example.com/article"
              className={`${input} font-mono text-[12px]`}
            />
            <button
              type="button"
              className={`${btnPrimary} shrink-0`}
              disabled={clipBusy || !url.trim()}
              onClick={() => void clipURL()}
            >
              {clipBusy && <LoaderCircle size={14} className="animate-spin" />}
              {t("import.clipUrl")}
            </button>
          </div>
          {clipErr && <ErrorBox info={clipErr} />}
          {clipResult && (
            <div className="flex items-center gap-2 rounded-lg border border-ok/40 bg-ok-soft px-3 py-2 text-[12px]">
              <span className="min-w-0 flex-1 truncate font-mono">{clipResult.path}</span>
              <button
                type="button"
                className={`${btn} px-2 py-1 text-[12px]`}
                onClick={() => {
                  onClose();
                  onOpen(clipResult.path);
                }}
              >
                {t("import.openDraft")}
              </button>
            </div>
          )}
          <p className="text-[11.5px] leading-relaxed text-faint">{t("import.extensionHint")}</p>
        </div>
      )}

      {tab === "folder" && (
        <div className="mt-4 space-y-3">
          <p className="text-[12px] leading-relaxed text-muted">{t("import.folderDesc")}</p>
          <div className="flex gap-2">
            <input
              readOnly
              value={dir}
              placeholder={t("import.folderPlaceholder")}
              className={`${input} font-mono text-[12px]`}
              title={dir}
            />
            <button type="button" className={`${btn} shrink-0`} onClick={() => void pickFolder()}>
              <FolderOpen size={14} />
              {t("import.chooseFolder")}
            </button>
          </div>
          <label className="flex items-center gap-2 text-[12px] text-muted">
            <span>{t("import.target")}</span>
            <Select
              value={layout}
              onChange={setLayout}
              ariaLabel={t("import.target")}
              options={[
                { value: "draft", label: t("create.layoutDraft") },
                { value: "post", label: t("create.layoutPost") },
              ]}
            />
          </label>
          <button
            type="button"
            className={btnPrimary}
            disabled={!dir || importBusy}
            onClick={() => void importFolder()}
          >
            {importBusy && <LoaderCircle size={14} className="animate-spin" />}
            {t("import.importFolder")}
          </button>
          {importErr && <ErrorBox info={importErr} />}
          {importResult && (
            <div className="rounded-lg border border-ok/40 bg-ok-soft px-3 py-2 text-[12px] text-ok">
              {t("import.folderDone", { n: importResult.imported })}
              {importResult.skipped > 0 && ` · ${t("import.skipped", { n: importResult.skipped })}`}
              {importResult.errors && importResult.errors.length > 0 && (
                <ul className="mt-1 list-disc pl-5 text-[11px] text-muted">
                  {importResult.errors.map((err, i) => (
                    <li key={i}>{err}</li>
                  ))}
                </ul>
              )}
            </div>
          )}
        </div>
      )}

      {tab === "clipboard" && (
        <div className="mt-4 space-y-3">
          <p className="text-[12px] leading-relaxed text-muted">{t("import.clipboardDesc")}</p>
          <button
            type="button"
            className={btnPrimary}
            disabled={pasteBusy}
            onClick={() => void importClipboard()}
          >
            {pasteBusy ? (
              <LoaderCircle size={14} className="animate-spin" />
            ) : (
              <ClipboardIcon size={14} />
            )}
            {t("import.fromClipboard")}
          </button>
          {pasteErr && <ErrorBox info={pasteErr} />}
          {pasteResult && (
            <div className="flex items-center gap-2 rounded-lg border border-ok/40 bg-ok-soft px-3 py-2 text-[12px]">
              <span className="min-w-0 flex-1 truncate font-mono">{pasteResult.path}</span>
              <button
                type="button"
                className={`${btn} px-2 py-1 text-[12px]`}
                onClick={() => {
                  onClose();
                  onOpen(pasteResult.path);
                }}
              >
                {t("import.openDraft")}
              </button>
            </div>
          )}
        </div>
      )}

      <div className="mt-5 flex justify-end">
        <button type="button" className={btn} onClick={onClose}>
          {t("common.close")}
        </button>
      </div>
    </Modal>
  );
}
