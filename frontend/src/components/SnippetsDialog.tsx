import { useCallback, useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { FilePlus2, FileStack, LoaderCircle, Save, Trash2 } from "lucide-react";
import * as AppService from "../../bindings/github.com/alan22333/inkdesk/internal/service/appservice";
import type { Snippet } from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import { ErrorBox } from "./ErrorBox";
import { Modal } from "./Modal";
import { errorInfo, type ErrorInfo } from "../lib/errors";
import { badge, btn, btnDanger, btnPrimary, input, inputBase } from "../lib/ui";

type Kind = "snippet" | "template";

const blank = (kind: Kind): Snippet =>
  ({ id: "", name: "", kind, description: "", content: "", createdAt: 0, updatedAt: 0 }) as Snippet;

export function SnippetsDialog({
  onClose,
  onInsert,
}: {
  onClose: () => void;
  /** When provided, the dialog can insert the selected snippet into the editor. */
  onInsert?: (content: string, snippet: Snippet) => void;
}) {
  const { t } = useTranslation();
  const [items, setItems] = useState<Snippet[]>([]);
  const [kind, setKind] = useState<Kind>("snippet");
  const [editing, setEditing] = useState<Snippet | null>(null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<ErrorInfo | null>(null);
  const [savedId, setSavedId] = useState("");

  const load = useCallback(async (preferKind?: Kind) => {
    setLoading(true);
    setErr(null);
    try {
      const list = (await AppService.Snippets()) ?? [];
      setItems(list);
      const k = preferKind ?? kind;
      const first = list.find((s) => s.kind === k) ?? null;
      setEditing(first);
    } catch (e) {
      setErr(errorInfo(e));
    } finally {
      setLoading(false);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    void load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const list = useMemo(() => items.filter((s) => s.kind === kind), [items, kind]);

  const switchKind = (k: Kind) => {
    setKind(k);
    setSavedId("");
    const first = items.find((s) => s.kind === k) ?? null;
    setEditing(first);
  };

  const select = (s: Snippet) => {
    setEditing({ ...s });
    setSavedId("");
    setErr(null);
  };

  const startNew = () => {
    setEditing(blank(kind));
    setSavedId("");
    setErr(null);
  };

  const patch = (p: Partial<Snippet>) => {
    setEditing((prev) => (prev ? { ...prev, ...p } : prev));
  };

  const save = useCallback(async (): Promise<Snippet | null> => {
    if (!editing) return null;
    const name = editing.name.trim();
    if (!name) return null;
    setBusy(true);
    setErr(null);
    try {
      const existingIds = new Set(items.map((s) => s.id));
      const out = (await AppService.SaveSnippet({ ...editing, name })) ?? [];
      setItems(out);
      const saved =
        (editing.id ? out.find((s) => s.id === editing.id) : undefined) ??
        out.find((s) => !existingIds.has(s.id)) ??
        out.find((s) => s.name === name && s.kind === editing.kind) ??
        null;
      if (saved) {
        setEditing({ ...saved });
        setKind(saved.kind === "template" ? "template" : "snippet");
        setSavedId(saved.id);
      }
      return saved;
    } catch (e) {
      setErr(errorInfo(e));
      return null;
    } finally {
      setBusy(false);
    }
  }, [editing, items]);

  const remove = async () => {
    if (!editing?.id || busy) return;
    setBusy(true);
    setErr(null);
    try {
      const out = (await AppService.DeleteSnippet(editing.id)) ?? [];
      setItems(out);
      const next = out.find((s) => s.kind === kind) ?? null;
      setEditing(next);
      setSavedId("");
    } catch (e) {
      setErr(errorInfo(e));
    } finally {
      setBusy(false);
    }
  };

  const insert = async () => {
    if (!editing || !onInsert || busy) return;
    let target: Snippet | null = editing;
    if (!editing.id || editing.name.trim() !== items.find((s) => s.id === editing.id)?.name || !savedId) {
      // Save first so edits made in the dialog are what gets inserted.
      target = await save();
    }
    if (target) onInsert(target.content, target);
  };

  const canSave = !!editing && editing.name.trim() !== "" && !busy;
  const isSaved = !!editing?.id && savedId === editing.id;

  return (
    <Modal title={t("snippets.title")} onClose={onClose} width={760}>
      <div className="flex min-h-[420px] gap-0">
        <div className="flex w-[230px] shrink-0 flex-col border-r border-line pr-3">
          <div className="mb-2 flex items-center gap-1.5">
            <div className="flex flex-1 items-center gap-0.5 rounded-lg border border-line bg-paper p-0.5">
              {(["snippet", "template"] as Kind[]).map((k) => (
                <button
                  key={k}
                  type="button"
                  onClick={() => switchKind(k)}
                  className={`flex-1 rounded-md px-2 py-1 text-[12px] transition-colors ${
                    kind === k ? "bg-accent-soft font-medium text-accent" : "text-muted hover:text-ink"
                  }`}
                >
                  {t(`snippets.kind.${k}`)}
                </button>
              ))}
            </div>
            <button
              type="button"
              className={btn}
              title={t("snippets.new")}
              aria-label={t("snippets.new")}
              onClick={startNew}
            >
              <FilePlus2 size={14} />
            </button>
          </div>
          {loading ? (
            <div className="flex flex-1 items-center justify-center text-faint">
              <LoaderCircle size={16} className="animate-spin" />
            </div>
          ) : list.length === 0 ? (
            <div className="flex flex-1 flex-col items-center justify-center gap-2 px-3 text-center text-[12px] text-faint">
              <FileStack size={20} className="text-faint" />
              {t("snippets.empty")}
            </div>
          ) : (
            <div className="min-h-0 flex-1 space-y-1 overflow-auto">
              {list.map((s) => {
                const active = editing?.id !== "" && editing?.id === s.id;
                return (
                  <button
                    key={s.id}
                    type="button"
                    onClick={() => select(s)}
                    className={`block w-full rounded-lg px-2.5 py-2 text-left transition-colors ${
                      active ? "bg-accent-soft" : "hover:bg-hover"
                    }`}
                  >
                    <div className={`truncate text-[12.5px] ${active ? "font-medium text-accent" : "text-ink"}`}>
                      {s.name}
                    </div>
                    <div className="mt-0.5 line-clamp-2 whitespace-pre-wrap break-words font-mono text-[10.5px] leading-snug text-faint">
                      {s.content.replace(/\s+/g, " ").slice(0, 72) || "—"}
                    </div>
                  </button>
                );
              })}
            </div>
          )}
        </div>

        <div className="min-w-0 flex-1 pl-4">
          {err && <ErrorBox info={err} className="mb-2" />}
          {!editing ? (
            <div className="flex h-full flex-col items-center justify-center gap-3 text-center text-[12.5px] text-muted">
              <div>{t("snippets.hint")}</div>
              <button type="button" className={btn} onClick={startNew}>
                <FilePlus2 size={14} />
                {t("snippets.new")}
              </button>
            </div>
          ) : (
            <div className="flex h-full flex-col gap-2.5">
              <div className="flex items-center gap-2">
                <span className={`${badge} bg-code text-muted`}>
                  {t(`snippets.kind.${editing.kind === "template" ? "template" : "snippet"}`)}
                </span>
                <span className="text-[11.5px] text-faint">
                  {t(editing.kind === "template" ? "snippets.templateHint" : "snippets.snippetHint")}
                </span>
              </div>
              <label className="block">
                <span className="mb-1 block text-[12px] text-muted">{t("snippets.name")}</span>
                <input
                  value={editing.name}
                  onChange={(e) => patch({ name: e.target.value })}
                  placeholder={t("snippets.namePlaceholder")}
                  className={input}
                />
              </label>
              <label className="block">
                <span className="mb-1 block text-[12px] text-muted">{t("snippets.description")}</span>
                <input
                  value={editing.description ?? ""}
                  onChange={(e) => patch({ description: e.target.value })}
                  placeholder={t("snippets.descriptionPlaceholder")}
                  className={input}
                />
              </label>
              <label className="flex min-h-0 flex-1 flex-col">
                <span className="mb-1 block text-[12px] text-muted">{t("snippets.content")}</span>
                <textarea
                  value={editing.content}
                  onChange={(e) => patch({ content: e.target.value })}
                  placeholder={t("snippets.contentPlaceholder")}
                  className={`${inputBase} min-h-[170px] flex-1 resize-none font-mono text-[12px] leading-relaxed`}
                />
                <span className="mt-1 block text-[11px] leading-relaxed text-faint">
                  {t("snippets.varsHint")}
                </span>
              </label>
              <div className="flex items-center gap-2 pt-1">
                {editing.id && (
                  <button
                    type="button"
                    className={`${btnDanger} h-8 px-2.5 py-1 text-[12px]`}
                    disabled={busy}
                    onClick={() => void remove()}
                  >
                    <Trash2 size={13} />
                    {t("snippets.delete")}
                  </button>
                )}
                <span className="ml-auto text-[11px] text-faint">
                  {isSaved ? t("snippets.saved") : ""}
                </span>
                {onInsert && (
                  <button
                    type="button"
                    className={btn}
                    disabled={!canSave}
                    onClick={() => void insert()}
                  >
                    {t("snippets.insert")}
                  </button>
                )}
                <button
                  type="button"
                  className={btnPrimary}
                  disabled={!canSave}
                  onClick={() => void save()}
                >
                  {busy ? <LoaderCircle size={14} className="animate-spin" /> : <Save size={14} />}
                  {t("snippets.save")}
                </button>
              </div>
            </div>
          )}
        </div>
      </div>
    </Modal>
  );
}
