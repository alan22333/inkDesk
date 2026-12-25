import { useCallback, useEffect, useMemo, useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { ExternalLink, FileCode2, FolderOpen, LoaderCircle, Plus, RefreshCw, RotateCcw, TriangleAlert, X } from "lucide-react";
import { showError } from "../actions";
import * as AppService from "../../bindings/github.com/alan22333/inkdesk/internal/service/appservice";
import { CodeEditor } from "../components/CodeEditor";
import { ErrorBox } from "../components/ErrorBox";
import { Select } from "../components/Select";
import * as ConfigService from "../../bindings/github.com/alan22333/inkdesk/internal/service/configservice";
import type {
  ConfigFile,
  ConfigValue,
} from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import { FieldType } from "../../bindings/github.com/alan22333/inkdesk/internal/engine/models";
import type { Field } from "../../bindings/github.com/alan22333/inkdesk/internal/engine/models";
import { errorInfo, type ErrorInfo } from "../lib/errors";
import { badge, btn, btnPrimary, iconBtn, input, inputBase } from "../lib/ui";
import { useApp } from "../store";

interface Pair {
  key: string;
  value: string;
}

function snapshot(file: ConfigFile): Record<string, string> {
  const out: Record<string, string> = {};
  for (const cv of file.values ?? []) {
    out[(cv.path ?? []).join(".")] = JSON.stringify([cv.present, cv.value ?? null]);
  }
  return out;
}

function pairsOf(value: unknown): Pair[] {
  if (!Array.isArray(value)) return [];
  return value.map((p) => {
    const o = (p ?? {}) as Record<string, unknown>;
    return { key: String(o.key ?? ""), value: String(o.value ?? "") };
  });
}

function cleanPairs(list: Pair[]): Pair[] {
  return list.map((p) => ({ key: p.key.trim(), value: p.value })).filter((p) => p.key !== "");
}

function StringControl({
  field,
  value,
  onCommit,
}: {
  field: Field;
  value: string;
  onCommit: (v: string) => void;
}) {
  const [local, setLocal] = useState(value);
  useEffect(() => setLocal(value), [value]);
  const commit = () => {
    if (local !== value) onCommit(local);
  };
  if (field.type === FieldType.TypeText) {
    return (
      <textarea
        rows={3}
        value={local}
        onChange={(e) => setLocal(e.target.value)}
        onBlur={commit}
        className={`${input} resize-y leading-relaxed`}
      />
    );
  }
  return (
    <input
      value={local}
      onChange={(e) => setLocal(e.target.value)}
      onBlur={commit}
      onKeyDown={(e) => {
        if (e.key === "Enter") (e.target as HTMLInputElement).blur();
      }}
      className={input}
    />
  );
}

function NumberControl({
  value,
  present,
  onCommit,
}: {
  value: number;
  present: boolean;
  onCommit: (v: number) => void;
}) {
  const display = (p: boolean, v: number) => (p ? String(v) : "");
  const [local, setLocal] = useState(() => display(present, value));
  useEffect(() => setLocal(display(present, value)), [present, value]);
  const { t } = useTranslation();

  const parsed = local.trim() === "" ? null : Number(local);
  const invalid = local.trim() !== "" && (parsed === null || !Number.isFinite(parsed));

  const commit = () => {
    if (invalid || parsed === null) {
      setLocal(display(present, value));
      return;
    }
    if (!present || parsed !== value) onCommit(parsed);
  };

  return (
    <div className="flex items-center gap-2">
      <input
        type="number"
        value={local}
        onChange={(e) => setLocal(e.target.value)}
        onBlur={commit}
        onKeyDown={(e) => {
          if (e.key === "Enter") (e.target as HTMLInputElement).blur();
        }}
        className={`${inputBase} w-[160px] ${invalid ? "border-danger" : ""}`}
      />
      {invalid && <span className="text-[11px] text-danger">{t("config.numberInvalid")}</span>}
    </div>
  );
}

function BoolControl({ value, onCommit }: { value: boolean; onCommit: (v: boolean) => void }) {
  return (
    <label className="inline-flex items-center gap-2 text-[12px] text-muted">
      <input
        type="checkbox"
        checked={value}
        onChange={(e) => onCommit(e.target.checked)}
        className="h-4 w-4 cursor-pointer"
      />
      <span className="font-mono">{value ? "true" : "false"}</span>
    </label>
  );
}

function SelectControl({
  field,
  value,
  onCommit,
}: {
  field: Field;
  value: string;
  onCommit: (v: string) => void;
}) {
  const { t } = useTranslation();
  const options = field.options ?? [];
  const known = options.some((o) => o.value === value);
  const opts = [
    ...(known ? [] : [{ value, label: value || "—" }]),
    ...options.map((o) => ({ value: o.value, label: o.label || o.value })),
  ];
  return (
    <Select
      value={value}
      onChange={onCommit}
      options={opts}
      ariaLabel={field.label}
      searchPlaceholder={t("select.search")}
      emptyText={t("select.empty")}
      className="min-w-[220px]"
    />
  );
}

function ListControl({
  value,
  placeholder,
  onCommit,
}: {
  value: string[];
  placeholder: string;
  onCommit: (v: string[]) => void;
}) {
  const toText = (v: string[]) => v.join("\n");
  const [local, setLocal] = useState(() => toText(value));
  useEffect(() => setLocal(toText(value)), [value]);
  const commit = () => {
    const lines = local
      .split("\n")
      .map((s) => s.trim())
      .filter(Boolean);
    if (JSON.stringify(lines) !== JSON.stringify(value)) onCommit(lines);
  };
  return (
    <textarea
      rows={Math.min(8, Math.max(3, local.split("\n").length))}
      value={local}
      placeholder={placeholder}
      onChange={(e) => setLocal(e.target.value)}
      onBlur={commit}
      spellCheck={false}
      className={`${input} resize-y font-mono text-[12px] leading-relaxed`}
    />
  );
}

function MapControl({
  value,
  onCommit,
  placeholderKey,
  placeholderValue,
  addLabel,
}: {
  value: Pair[];
  onCommit: (v: Pair[]) => void;
  placeholderKey: string;
  placeholderValue: string;
  addLabel: string;
}) {
  const [local, setLocal] = useState<Pair[]>(() => pairsOf(value));
  useEffect(() => setLocal(pairsOf(value)), [value]);

  const commit = (list: Pair[]) => {
    const c = cleanPairs(list);
    if (JSON.stringify(c) !== JSON.stringify(cleanPairs(pairsOf(value)))) onCommit(c);
  };

  return (
    <div className="space-y-1.5">
      {local.map((p, i) => (
        <div key={i} className="flex items-center gap-2">
          <input
            value={p.key}
            placeholder={placeholderKey}
            onChange={(e) =>
              setLocal(local.map((x, j) => (j === i ? { ...x, key: e.target.value } : x)))
            }
            onBlur={() => commit(local)}
            className={`${inputBase} w-[180px] font-mono text-[12px]`}
          />
          <input
            value={p.value}
            placeholder={placeholderValue}
            onChange={(e) =>
              setLocal(local.map((x, j) => (j === i ? { ...x, value: e.target.value } : x)))
            }
            onBlur={() => commit(local)}
            className={`${inputBase} min-w-[120px] flex-1 font-mono text-[12px]`}
          />
          <button
            type="button"
            className={iconBtn}
            onClick={() => {
              const next = local.filter((_, j) => j !== i);
              setLocal(next);
              commit(next);
            }}
          >
            <X size={14} />
          </button>
        </div>
      ))}
      <button
        type="button"
        className={btn}
        onClick={() => setLocal([...local, { key: "", value: "" }])}
      >
        <Plus size={14} />
        {addLabel}
      </button>
    </div>
  );
}

interface FieldRowProps {
  field: Field;
  cv: ConfigValue | undefined;
  comment: string;
  base: string | undefined;
  onCommit: (field: Field, value: unknown) => void;
}

function FieldRow({ field, cv, comment, base, onCommit }: FieldRowProps) {
  const { t } = useTranslation();
  const pathKey = (field.path ?? []).join(".");
  const present = cv?.present ?? false;
  const value = cv?.value;
  const changed = base !== undefined && base !== JSON.stringify([present, value ?? null]);
  const baseVal = base !== undefined ? (JSON.parse(base) as [boolean, unknown]) : null;
  const canRestore = changed && baseVal !== null && baseVal[0] === true;

  const commit = (v: unknown) => onCommit(field, v);

  let control: ReactNode;
  switch (field.type) {
    case FieldType.TypeNumber:
      control = (
        <NumberControl
          value={typeof value === "number" ? value : 0}
          present={present && typeof value === "number"}
          onCommit={commit}
        />
      );
      break;
    case FieldType.TypeBool:
      control = <BoolControl value={value === true} onCommit={commit} />;
      break;
    case FieldType.TypeSelect:
      control = (
        <SelectControl field={field} value={String(value ?? "")} onCommit={commit} />
      );
      break;
    case FieldType.TypeList:
      control = (
        <ListControl
          value={Array.isArray(value) ? (value as string[]) : []}
          placeholder={t("config.listPlaceholder")}
          onCommit={commit}
        />
      );
      break;
    case FieldType.TypeMap:
      control = (
        <MapControl
          value={pairsOf(value)}
          onCommit={commit}
          placeholderKey={t("config.mapKey")}
          placeholderValue={t("config.mapValue")}
          addLabel={t("config.mapAdd")}
        />
      );
      break;
    case FieldType.TypeText:
    case FieldType.TypeString:
    default:
      control = (
        <StringControl
          field={field}
          value={typeof value === "string" ? value : ""}
          onCommit={commit}
        />
      );
      break;
  }

  return (
    <div
      className={`rounded-xl border px-4 py-3 transition-colors ${
        changed ? "border-accent/40 bg-accent-soft/40" : "border-transparent"
      }`}
    >
      <div className="flex items-start gap-4">
        <div className="w-[240px] shrink-0">
          <div className="flex flex-wrap items-center gap-2">
            <span className="text-[13px] font-medium">{field.label}</span>
            {changed && (
              <span className={`${badge} bg-accent-soft text-accent`}>
                {t("config.modified")}
              </span>
            )}
            {!present && !changed && (
              <span className="text-[11px] text-faint">{t("config.unset")}</span>
            )}
          </div>
          <code
            className="mt-0.5 block truncate text-[11px] text-faint"
            title={pathKey}
          >
            {pathKey}
          </code>
          {(comment || field.help) && (
            <p className="mt-1.5 whitespace-pre-wrap text-[11.5px] leading-relaxed text-muted">
              {comment || field.help}
            </p>
          )}
        </div>
        <div className="min-w-0 flex-1">{control}</div>
        {canRestore && (
          <button
            type="button"
            className={iconBtn}
            title={t("config.restore")}
            onClick={() => commit(baseVal[1])}
          >
            <RotateCcw size={15} />
          </button>
        )}
      </div>
    </div>
  );
}

export default function ConfigPage({ schemaId }: { schemaId: "site" | "theme" }) {
  const { t } = useTranslation();
  const toast = useApp((s) => s.toast);
  const engine = useApp((s) => s.site?.engine);

  const [files, setFiles] = useState<ConfigFile[] | null>(null);
  const [err, setErr] = useState<ErrorInfo | null>(null);
  const [baseline, setBaseline] = useState<Record<string, string> | null>(null);
  const [tab, setTab] = useState<"form" | "raw">("form");
  const [raw, setRaw] = useState("");
  const [rawRev, setRawRev] = useState(0);
  const [rawSaving, setRawSaving] = useState(false);
  const [rawErr, setRawErr] = useState<ErrorInfo | null>(null);

  const file = useMemo(
    () => (files ? files.find((f) => f.schema.id === schemaId) ?? null : null),
    [files, schemaId]
  );
  const isToml = !!file && file.schema.file.toLowerCase().endsWith(".toml");

  const load = useCallback(async () => {
    try {
      const list = (await ConfigService.List()) ?? [];
      setFiles(list);
      setErr(null);
      const found = list.find((f) => f.schema.id === schemaId);
      if (found) {
        const snap = snapshot(found);
        setBaseline(snap);
        setRaw(found.raw);
        setRawRev((r) => r + 1);
      }
    } catch (e) {
      setErr(errorInfo(e));
    }
  }, [schemaId]);

  useEffect(() => {
    void load();
  }, [load]);

  const valueMap = useMemo(() => {
    const m = new Map<string, ConfigValue>();
    if (file) for (const cv of file.values ?? []) m.set((cv.path ?? []).join("."), cv);
    return m;
  }, [file]);

  const applyUpdated = useCallback(
    (updated: ConfigFile, resetBaseline: boolean) => {
      setFiles((prev) => (prev ? prev.map((f) => (f.schema.id === updated.schema.id ? updated : f)) : prev));
      if (resetBaseline) setBaseline(snapshot(updated));
    },
    []
  );

  const commitField = useCallback(
    async (field: Field, value: unknown) => {
      try {
        const updated = await ConfigService.SetValue(schemaId, field.path ?? [], value);
        applyUpdated(updated, false);
      } catch (e) {
        showError(e);
      }
    },
    [schemaId, applyUpdated]
  );

  const openRaw = () => {
    if (!file) return;
    setRaw(file.raw);
    setRawRev((r) => r + 1);
    setRawErr(null);
    setTab("raw");
  };

  const saveRaw = async () => {
    if (!file || rawSaving) return;
    setRawSaving(true);
    setRawErr(null);
    try {
      const updated = await ConfigService.SaveRaw(schemaId, raw);
      applyUpdated(updated, true);
      toast("info", t("config.saved"));
    } catch (e) {
      setRawErr(errorInfo(e));
    } finally {
      setRawSaving(false);
    }
  };

  const rawDirty = !!file && raw !== file.raw;

  const showRaw = () => {
    if (!file) return;
    if (tab === "raw") return;
    if (rawDirty) {
      setTab("raw");
      return;
    }
    openRaw();
  };

  useEffect(() => {
    if (tab !== "raw") return;
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && !e.altKey && e.key.toLowerCase() === "s") {
        e.preventDefault();
        if (rawDirty && !rawSaving) void saveRaw();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  });

  const renderBody = () => {
    if (err) {
      return (
        <div className="px-6">
          <ErrorBox info={err} />
          <button type="button" className={`${btn} mt-3`} onClick={() => void load()}>
            {t("common.retry")}
          </button>
        </div>
      );
    }
    if (files === null) {
      return (
        <div className="flex h-40 items-center justify-center text-[13px] text-faint">
          {t("config.loading")}
        </div>
      );
    }
    if (!file) {
      const jsConfig = engine === "docusaurus";
      return (
        <div className="mx-auto mt-8 max-w-[540px] rounded-xl border border-line bg-raised px-6 py-8 text-center text-[13px] leading-relaxed text-muted">
          <FileCode2 size={30} strokeWidth={1.4} className="mx-auto mb-3 text-faint" />
          <div className="mb-1.5 font-medium text-ink">
            {t(jsConfig ? "config.jsConfigTitle" : "config.missingSchemaTitle")}
          </div>
          {t(jsConfig ? "config.jsConfigBody" : "config.missingSchemaBody")}
        </div>
      );
    }

    if (file.schema.readOnly) {
      return (
        <div className="flex min-h-0 flex-1 flex-col px-6 pb-5">
          <div className="mb-3 flex items-start gap-2 rounded-lg border border-line bg-raised px-3 py-2 text-[12px] leading-relaxed text-muted">
            <TriangleAlert size={14} className="mt-0.5 shrink-0 text-faint" />
            <span className="flex-1">{t("config.readOnlyBody")}</span>
          </div>
          <div className="min-h-0 flex-1 overflow-hidden rounded-xl border border-line bg-raised">
            <CodeEditor doc={file.raw} lang="yaml" readOnly className="h-full" />
          </div>
          <div className="mt-3 flex flex-wrap items-center gap-2">
            <button
              type="button"
              className={btn}
              onClick={() => void AppService.OpenExternalFile(file.schema.file).catch(showError)}
            >
              <ExternalLink size={14} />
              {t("config.openExternal")}
            </button>
            <button
              type="button"
              className={btn}
              onClick={() => void AppService.RevealPath(file.schema.file).catch(showError)}
            >
              <FolderOpen size={14} />
              {t("config.revealFile")}
            </button>
          </div>
        </div>
      );
    }

    if (tab === "raw") {
      return (
        <div className="flex min-h-0 flex-1 flex-col px-6 pb-5">
          {file.error && (
            <div className="mb-3 flex items-start gap-2 rounded-lg border border-warn/40 bg-warn-soft px-3 py-2 text-[12px] text-warn">
              <TriangleAlert size={14} className="mt-0.5 shrink-0" />
              <span className="break-words">{t("config.rawParseError", { error: file.error })}</span>
            </div>
          )}
          {rawErr && <ErrorBox info={rawErr} className="mb-3" />}
          <div
            className={`min-h-0 flex-1 overflow-hidden rounded-xl border bg-raised ${
              rawDirty ? "border-accent/50" : "border-line"
            }`}
          >
            <CodeEditor key={rawRev} doc={raw} lang="yaml" onChange={setRaw} className="h-full" />
          </div>
          <div className="mt-3 flex items-center gap-3">
            <span className="text-[12px] text-muted">
              {rawDirty ? t("config.rawUnsaved") : t("config.rawClean")}
            </span>
            <div className="ml-auto flex gap-2">
              <button type="button" className={btn} onClick={openRaw} disabled={!rawDirty}>
                {t("config.rawDiscard")}
              </button>
              <button
                type="button"
                className={btnPrimary}
                onClick={() => void saveRaw()}
                disabled={!rawDirty || rawSaving}
              >
                {rawSaving && <LoaderCircle size={14} className="animate-spin" />}
              {rawSaving ? t("config.saving") : t("config.save")}
              </button>
            </div>
          </div>
        </div>
      );
    }

    return (
      <div className="min-h-0 flex-1 overflow-auto px-6 pb-8">
        {!file.exists && (
          <div className="mb-4 rounded-lg border border-warn/40 bg-warn-soft px-3 py-2 text-[12px] text-warn">
            {t("config.missingFile")}
          </div>
        )}
        {file.error && (
          <div className="mb-4 flex items-start gap-2 rounded-lg border border-warn/40 bg-warn-soft px-3 py-2 text-[12px] text-warn">
            <TriangleAlert size={14} className="mt-0.5 shrink-0" />
            <div className="min-w-0 flex-1">
              <div className="break-words">{t("config.rawParseError", { error: file.error })}</div>
              <button type="button" className="mt-1 underline" onClick={openRaw}>
                {t("config.openRaw")}
              </button>
            </div>
          </div>
        )}
        {(file.schema.groups ?? []).map((group) => (
          <section key={group.label} className="mb-5">
            <h2 className="mb-2 mt-1 text-[11.5px] font-semibold uppercase tracking-wider text-faint">
              {group.label}
            </h2>
            <div className="space-y-1.5">
              {(group.fields ?? []).map((field) => {
                const key = (field.path ?? []).join(".");
                return (
                  <FieldRow
                    key={key}
                    field={field}
                    cv={valueMap.get(key)}
                    comment={(file.comments ?? {})[key] ?? ""}
                    base={baseline?.[key]}
                    onCommit={(f, v) => void commitField(f, v)}
                  />
                );
              })}
            </div>
          </section>
        ))}
      </div>
    );
  };

  const tabBtn = (active: boolean) =>
    `rounded-md px-2.5 py-1 text-[12px] transition-colors ${
      active ? "bg-accent-soft font-medium text-accent" : "text-muted hover:text-ink"
    }`;

  return (
    <div className="flex h-full min-h-0 flex-col">
      <header className="flex items-center gap-3 px-6 pb-3 pt-1">
        <h1 className="text-[18px] font-semibold">
          {schemaId === "site" ? t("config.siteTitle") : t("config.themeTitle")}
        </h1>
        {file && (
          <span className="truncate font-mono text-[12px] text-faint">{file.schema.file}</span>
        )}
        <div className="ml-auto flex items-center gap-2">
          {file?.schema.readOnly ? (
            <button
              type="button"
              className={btn}
              onClick={() => void AppService.OpenExternalFile(file.schema.file).catch(showError)}
            >
              <ExternalLink size={14} />
              {t("config.openExternal")}
            </button>
          ) : (
            <div className="flex items-center gap-0.5 rounded-lg border border-line bg-raised p-0.5">
              <button type="button" className={tabBtn(tab === "form")} onClick={() => setTab("form")}>
                {t("config.tabForm")}
              </button>
              <button
                type="button"
                className={tabBtn(tab === "raw")}
                onClick={showRaw}
                disabled={!file}
              >
                {t(isToml ? "config.tabRawToml" : "config.tabRaw")}
                {rawDirty && tab !== "raw" && (
                  <span className="ml-1 inline-block h-1.5 w-1.5 rounded-full bg-warn align-middle" />
                )}
              </button>
            </div>
          )}
          <button
            type="button"
            className={iconBtn}
            title={t("config.reload")}
            onClick={() => void load()}
          >
            <RefreshCw size={16} />
          </button>
        </div>
      </header>
      {renderBody()}
    </div>
  );
}
