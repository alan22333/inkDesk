import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Check, Layers, Pencil, Tags, Trash2, X } from "lucide-react";
import * as PostService from "../../bindings/github.com/alan22333/inkdesk/internal/service/postservice";
import type { PostSummary } from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import { showError } from "../actions";
import { btn, btnPrimary, iconBtn, inputBase } from "../lib/ui";
import { useApp } from "../store";
import { Modal } from "./Modal";

type Kind = "tags" | "categories";

interface Entry {
  name: string;
  count: number;
}

function collect(posts: PostSummary[], kind: Kind): Entry[] {
  const map = new Map<string, number>();
  for (const p of posts) {
    if (kind === "tags") {
      for (const tag of p.tags ?? []) {
        if (tag) map.set(tag, (map.get(tag) ?? 0) + 1);
      }
    } else {
      const parts = p.categories ?? [];
      for (let i = 1; i <= parts.length; i++) {
        const key = parts.slice(0, i).join(" / ");
        if (key) map.set(key, (map.get(key) ?? 0) + 1);
      }
    }
  }
  return Array.from(map.entries())
    .map(([name, count]) => ({ name, count }))
    .sort((a, b) => a.name.localeCompare(b.name, "zh-CN"));
}

export function TaxonomyDialog({
  posts,
  onClose,
  onChanged,
}: {
  posts: PostSummary[];
  onClose: () => void;
  onChanged: () => void | Promise<void>;
}) {
  const { t } = useTranslation();
  const toast = useApp((s) => s.toast);
  const [kind, setKind] = useState<Kind>("tags");
  const [editing, setEditing] = useState<string | null>(null);
  const [name, setName] = useState("");
  const [deleting, setDeleting] = useState<string | null>(null);
  const [busy, setBusy] = useState<string | null>(null);

  const entries = useMemo(() => collect(posts, kind), [posts, kind]);

  const run = async (from: string, to: string) => {
    if (busy) return;
    setBusy(from);
    try {
      const n = await PostService.UpdateTaxonomy(kind, from, to);
      toast("info", t(to ? "taxonomy.renamed" : "taxonomy.deleted", { from, to, n }));
      setEditing(null);
      setDeleting(null);
      await onChanged();
    } catch (e) {
      showError(e);
    } finally {
      setBusy(null);
    }
  };

  return (
    <Modal title={t("taxonomy.title")} onClose={onClose} width={620}>
      <p className="text-[12px] leading-relaxed text-muted">{t("taxonomy.desc")}</p>
      <div className="mt-3 flex items-center gap-0.5 rounded-lg border border-line bg-raised p-0.5">
        {(["tags", "categories"] as Kind[]).map((k) => (
          <button
            key={k}
            type="button"
            onClick={() => {
              setKind(k);
              setEditing(null);
              setDeleting(null);
            }}
            className={`inline-flex items-center gap-1.5 rounded-md px-2.5 py-1 text-[12px] transition-colors ${
              kind === k ? "bg-accent-soft font-medium text-accent" : "text-muted hover:text-ink"
            }`}
          >
            {k === "tags" ? <Tags size={13} /> : <Layers size={13} />}
            {t(k === "tags" ? "taxonomy.tags" : "taxonomy.categories")}
          </button>
        ))}
      </div>
      <div className="mt-3 max-h-[380px] overflow-auto rounded-lg border border-line">
        {entries.length === 0 ? (
          <div className="px-4 py-8 text-center text-[12.5px] text-faint">
            {t("taxonomy.empty")}
          </div>
        ) : (
          entries.map((e) => {
            const isEditing = editing === e.name;
            const isDeleting = deleting === e.name;
            return (
              <div
                key={e.name}
                className="flex items-center gap-2 border-b border-line px-3 py-2 last:border-b-0"
              >
                {isEditing ? (
                  <>
                    <input
                      autoFocus
                      value={name}
                      onChange={(ev) => setName(ev.target.value)}
                      onKeyDown={(ev) => {
                        if (ev.key === "Enter" && name.trim() && name.trim() !== e.name) {
                          void run(e.name, name.trim());
                        } else if (ev.key === "Escape") {
                          setEditing(null);
                        }
                      }}
                      className={`${inputBase} min-w-0 flex-1 py-1 text-[12px]`}
                    />
                    <button
                      type="button"
                      className={`${btnPrimary} px-2 py-1 text-[12px]`}
                      disabled={busy !== null || !name.trim() || name.trim() === e.name}
                      onClick={() => void run(e.name, name.trim())}
                    >
                      <Check size={13} />
                      {t("taxonomy.save")}
                    </button>
                    <button type="button" className={iconBtn} onClick={() => setEditing(null)}>
                      <X size={14} />
                    </button>
                  </>
                ) : isDeleting ? (
                  <>
                    <span className="min-w-0 flex-1 truncate text-[12px] text-danger">
                      {t("taxonomy.confirmDelete", { name: e.name })}
                    </span>
                    <button
                      type="button"
                      className={`${btn} border-danger/40 px-2 py-1 text-[12px] text-danger`}
                      disabled={busy !== null}
                      onClick={() => void run(e.name, "")}
                    >
                      {t("taxonomy.confirm")}
                    </button>
                    <button type="button" className={iconBtn} onClick={() => setDeleting(null)}>
                      <X size={14} />
                    </button>
                  </>
                ) : (
                  <>
                    <span className="min-w-0 flex-1 truncate text-[13px]">{e.name}</span>
                    <span className="rounded-full bg-code px-2 py-0.5 text-[11px] tabular-nums text-muted">
                      {e.count}
                    </span>
                    <button
                      type="button"
                      className={iconBtn}
                      title={t("taxonomy.rename")}
                      onClick={() => {
                        setEditing(e.name);
                        setName(e.name);
                        setDeleting(null);
                      }}
                    >
                      <Pencil size={14} />
                    </button>
                    <button
                      type="button"
                      className={`${iconBtn} hover:text-danger`}
                      title={t("taxonomy.delete")}
                      onClick={() => {
                        setDeleting(e.name);
                        setEditing(null);
                      }}
                    >
                      <Trash2 size={14} />
                    </button>
                  </>
                )}
              </div>
            );
          })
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
