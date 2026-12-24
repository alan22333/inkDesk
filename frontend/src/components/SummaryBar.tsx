import { useMemo, useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import {
  ChevronDown,
  ChevronUp,
  Clock3,
  Ellipsis,
  FileText,
  FolderTree,
  Plus,
  Tags,
  X,
} from "lucide-react";
import type { PostSummary } from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import {
  addTag,
  extraKeyProblem,
  formatCategories,
  fromInputDate,
  nowDate,
  parseCategories,
  removeTag,
  toInputDate,
  type PostFields,
} from "../lib/frontmatter";
import { allCategories, allTags } from "../lib/posts";
import { btn, btnPrimary, chip, chipAccent, input, inputBase, select } from "../lib/ui";

type Panel = "categories" | "tags" | "date" | "description" | "extra" | null;

interface SummaryBarProps {
  fields: PostFields;
  allPosts: PostSummary[];
  onChange: (patch: Partial<PostFields>) => void;
}

function Toggle({
  on,
  onChange,
  label,
}: {
  on: boolean;
  onChange: (v: boolean) => void;
  label: string;
}) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={on}
      aria-label={label}
      onClick={() => onChange(!on)}
      className={`relative h-[18px] w-8 rounded-full transition-colors ${
        on ? "bg-accent" : "bg-line"
      }`}
    >
      <span
        className={`absolute left-0.5 top-0.5 h-3.5 w-3.5 rounded-full bg-white shadow transition-transform ${
          on ? "translate-x-3.5" : "translate-x-0"
        }`}
      />
    </button>
  );
}

function ChipButton({
  active,
  icon,
  children,
  onClick,
}: {
  active: boolean;
  icon: ReactNode;
  children: ReactNode;
  onClick: () => void;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      className={`${
        active ? chipAccent : `${chip} hover:border-accent/50 hover:text-ink`
      } max-w-[320px]`}
    >
      {icon}
      <span className="truncate">{children}</span>
      {active ? <ChevronUp size={12} /> : <ChevronDown size={12} />}
    </button>
  );
}

export function SummaryBar({ fields, allPosts, onChange }: SummaryBarProps) {
  const { t } = useTranslation();
  const [panel, setPanel] = useState<Panel>(null);
  const [tagInput, setTagInput] = useState("");
  const [catInput, setCatInput] = useState("");
  const [newKey, setNewKey] = useState("");
  const [newRaw, setNewRaw] = useState("");
  const [extraErr, setExtraErr] = useState("");

  const catOptions = useMemo(() => allCategories(allPosts), [allPosts]);
  const tagOptions = useMemo(() => allTags(allPosts), [allPosts]);

  const toggle = (p: Exclude<Panel, null>) => {
    if (panel === p) {
      setPanel(null);
      return;
    }
    if (p === "categories") setCatInput(formatCategories(fields.categories));
    if (p === "tags") setTagInput("");
    if (p === "extra") {
      setNewKey("");
      setNewRaw("");
      setExtraErr("");
    }
    setPanel(p);
  };

  const commitCategories = () => {
    const cats = parseCategories(catInput);
    setCatInput(formatCategories(cats));
    if (JSON.stringify(cats) !== JSON.stringify(fields.categories)) {
      onChange({ categories: cats });
    }
  };

  const addTagValue = (raw: string) => {
    const next = addTag(fields.tags, raw);
    if (next !== fields.tags) onChange({ tags: next });
    setTagInput("");
  };

  const onTagInput = (v: string) => {
    if (/[,，]$/.test(v)) {
      let next = fields.tags;
      for (const part of v.split(/[,，]/)) next = addTag(next, part);
      if (next !== fields.tags) onChange({ tags: next });
      setTagInput("");
    } else {
      setTagInput(v);
    }
  };

  const addExtra = () => {
    const key = newKey.trim();
    const problem = extraKeyProblem(key, fields.extra);
    if (problem) {
      setExtraErr(t(`editor.extraErr.${problem}`));
      return;
    }
    const raw = newRaw.trim();
    if (!raw) {
      setExtraErr(t("editor.extraErr.emptyRaw"));
      return;
    }
    onChange({ extra: [...fields.extra, { key, raw }] });
    setNewKey("");
    setNewRaw("");
    setExtraErr("");
  };

  const displayTags = (() => {
    if (fields.tags.length === 0) return t("editor.noTags");
    const head = fields.tags.slice(0, 2).join("、");
    return fields.tags.length > 2 ? `${head} +${fields.tags.length - 2}` : head;
  })();

  const panelTitle: Record<Exclude<Panel, null>, string> = {
    categories: t("editor.panel.categories"),
    tags: t("editor.panel.tags"),
    date: t("editor.panel.date"),
    description: t("editor.panel.description"),
    extra: t("editor.panel.extra"),
  };

  return (
    <div className="shrink-0 border-b border-line px-6 pb-3 pt-4">
      <input
        value={fields.title}
        onChange={(e) => onChange({ title: e.target.value })}
        placeholder={t("editor.titlePlaceholder")}
        className="w-full bg-transparent text-[22px] font-semibold leading-snug text-ink outline-none placeholder:text-faint"
      />

      <div className="mt-2 flex flex-wrap items-center gap-2">
        <ChipButton
          active={panel === "categories"}
          onClick={() => toggle("categories")}
          icon={<FolderTree size={13} />}
        >
          {fields.categories.length > 0
            ? formatCategories(fields.categories)
            : t("editor.noCategory")}
        </ChipButton>
        <ChipButton
          active={panel === "tags"}
          onClick={() => toggle("tags")}
          icon={<Tags size={13} />}
        >
          {displayTags}
        </ChipButton>
        <ChipButton
          active={panel === "date"}
          onClick={() => toggle("date")}
          icon={<Clock3 size={13} />}
        >
          {fields.date || t("editor.noDate")}
        </ChipButton>
        <ChipButton
          active={panel === "description"}
          onClick={() => toggle("description")}
          icon={<FileText size={13} />}
        >
          {fields.description || t("editor.noDescription")}
        </ChipButton>
        <div className={`${chip} gap-2 py-1`}>
          {t("editor.toc")}
          <Toggle
            on={!!fields.toc}
            onChange={(v) => onChange({ toc: v })}
            label={t("editor.toc")}
          />
        </div>
        <button
          type="button"
          onClick={() => toggle("extra")}
          className={`${
            panel === "extra" ? chipAccent : `${chip} py-1 hover:border-accent/50 hover:text-ink`
          }`}
        >
          <Ellipsis size={13} />
          {t("editor.moreFields")}
          {fields.extra.length > 0 ? ` · ${fields.extra.length}` : ""}
        </button>
      </div>

      {panel && (
        <div className="fade-in mt-3 rounded-xl border border-line bg-paper p-3">
          <div className="mb-2 flex items-center justify-between">
            <span className="text-[12px] font-medium text-muted">{panelTitle[panel]}</span>
            <button
              type="button"
              className="rounded p-0.5 text-faint transition-colors hover:text-ink"
              onClick={() => setPanel(null)}
              aria-label={t("common.close")}
            >
              <X size={14} />
            </button>
          </div>

          {panel === "categories" && (
            <div className="space-y-2">
              <input
                autoFocus
                value={catInput}
                onChange={(e) => setCatInput(e.target.value)}
                onBlur={commitCategories}
                onKeyDown={(e) => {
                  if (e.nativeEvent.isComposing || e.keyCode === 229) return;
                  if (e.key === "Enter") commitCategories();
                }}
                list="ink-cat-suggest"
                placeholder={t("editor.catPlaceholder")}
                className={input}
              />
              <datalist id="ink-cat-suggest">
                {catOptions.map((c) => (
                  <option key={c} value={c} />
                ))}
              </datalist>
              <p className="text-[11px] text-faint">{t("editor.catHint")}</p>
              {catOptions.length > 0 && (
                <div className="flex flex-wrap gap-1.5">
                  {catOptions.map((c) => (
                    <button
                      key={c}
                      type="button"
                      className={chip}
                      onClick={() => {
                        const cats = parseCategories(c);
                        onChange({ categories: cats });
                        setCatInput(formatCategories(cats));
                      }}
                    >
                      {c}
                    </button>
                  ))}
                </div>
              )}
            </div>
          )}

          {panel === "tags" && (
            <div className="space-y-2">
              <div className={`${input} flex flex-wrap items-center gap-1.5 py-1.5`}>
                {fields.tags.map((tag) => (
                  <span
                    key={tag}
                    className="inline-flex items-center gap-0.5 rounded-full bg-accent-soft px-2 py-0.5 text-[12px] text-accent"
                  >
                    {tag}
                    <button
                      type="button"
                      className="rounded-full p-0.5 hover:bg-accent/20"
                      onClick={() => onChange({ tags: removeTag(fields.tags, tag) })}
                      aria-label={t("editor.removeTag", { tag })}
                    >
                      <X size={11} />
                    </button>
                  </span>
                ))}
                <input
                  autoFocus
                  value={tagInput}
                  onChange={(e) => onTagInput(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.nativeEvent.isComposing || e.keyCode === 229) return;
                    if (e.key === "Enter" || e.key === ",") {
                      e.preventDefault();
                      addTagValue(tagInput);
                    } else if (e.key === "Backspace" && tagInput === "" && fields.tags.length > 0) {
                      onChange({ tags: fields.tags.slice(0, -1) });
                    }
                  }}
                  list="ink-tag-suggest"
                  placeholder={fields.tags.length === 0 ? t("editor.tagPlaceholder") : ""}
                  className="min-w-[120px] flex-1 bg-transparent text-[13px] outline-none placeholder:text-faint"
                />
              </div>
              <datalist id="ink-tag-suggest">
                {tagOptions.map((tag) => (
                  <option key={tag} value={tag} />
                ))}
              </datalist>
              <p className="text-[11px] text-faint">{t("editor.tagHint")}</p>
            </div>
          )}

          {panel === "date" && (
            <div className="flex flex-wrap items-center gap-2">
              <input
                type="datetime-local"
                step={1}
                value={toInputDate(fields.date)}
                onChange={(e) =>
                  onChange({ date: e.target.value ? fromInputDate(e.target.value) : "" })
                }
                className={`${select} min-w-[200px]`}
              />
              <button type="button" className={btn} onClick={() => onChange({ date: nowDate() })}>
                {t("editor.now")}
              </button>
              <button type="button" className={btn} onClick={() => onChange({ date: "" })}>
                {t("editor.clearDate")}
              </button>
              <p className="w-full text-[11px] text-faint">{t("editor.dateHint")}</p>
            </div>
          )}

          {panel === "description" && (
            <textarea
              autoFocus
              rows={2}
              value={fields.description}
              onChange={(e) => onChange({ description: e.target.value })}
              placeholder={t("editor.descPlaceholder")}
              className={`${input} resize-none leading-relaxed`}
            />
          )}

          {panel === "extra" && (
            <div className="space-y-3">
              <label className="flex items-center gap-2 text-[12px] text-muted">
                <input
                  type="checkbox"
                  style={{ accentColor: "var(--accent)" }}
                  checked={fields.published === false}
                  onChange={(e) => onChange({ published: e.target.checked ? false : null })}
                />
                {t("editor.hidePost")}
              </label>
              {fields.extra.length === 0 && (
                <p className="text-[12px] text-faint">{t("editor.noExtra")}</p>
              )}
              {fields.extra.map((e, i) => (
                <div key={e.key} className="grid grid-cols-[150px_minmax(0,1fr)_auto] items-start gap-2">
                  <code className="truncate py-1.5 text-[12px] text-muted" title={e.key}>
                    {e.key}
                  </code>
                  <textarea
                    value={e.raw}
                    onChange={(ev) =>
                      onChange({
                        extra: fields.extra.map((x, j) => (j === i ? { ...x, raw: ev.target.value } : x)),
                      })
                    }
                    rows={Math.min(6, Math.max(1, e.raw.split("\n").length))}
                    spellCheck={false}
                    className={`${input} resize-y font-mono text-[12px] leading-relaxed`}
                  />
                  <button
                    type="button"
                    className="mt-1 rounded p-1 text-faint transition-colors hover:bg-hover hover:text-danger"
                    onClick={() => onChange({ extra: fields.extra.filter((_, j) => j !== i) })}
                    title={t("editor.removeField")}
                  >
                    <X size={14} />
                  </button>
                </div>
              ))}
              <div className="flex flex-wrap items-start gap-2 border-t border-line pt-3">
                <input
                  value={newKey}
                  onChange={(e) => {
                    setNewKey(e.target.value);
                    setExtraErr("");
                  }}
                  placeholder={t("editor.extraKeyPlaceholder")}
                  className={`${inputBase} w-[150px] font-mono text-[12px]`}
                />
                <input
                  value={newRaw}
                  onChange={(e) => {
                    setNewRaw(e.target.value);
                    setExtraErr("");
                  }}
                  onKeyDown={(e) => {
                    if (e.nativeEvent.isComposing || e.keyCode === 229) return;
                    if (e.key === "Enter") addExtra();
                  }}
                  placeholder={t("editor.extraRawPlaceholder")}
                  className={`${inputBase} min-w-[160px] flex-1 font-mono text-[12px]`}
                />
                <button type="button" className={btnPrimary} onClick={addExtra}>
                  <Plus size={14} />
                  {t("editor.addExtra")}
                </button>
              </div>
              {extraErr && <p className="text-[12px] text-danger">{extraErr}</p>}
              <p className="text-[11px] text-faint">{t("editor.extraHint")}</p>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
