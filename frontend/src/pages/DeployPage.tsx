import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Browser } from "@wailsio/runtime";
import {
  ArrowDownToLine,
  ArrowUpToLine,
  Check,
  CircleCheck,
  CircleX,
  ChevronDown,
  ChevronUp,
  ExternalLink,
  GitBranch,
  GitMerge,
  Globe,
  LoaderCircle,
  Plus,
  RefreshCw,
  ShieldCheck,
  Sparkles,
} from "lucide-react";
import * as AppService from "../../bindings/github.com/alan22333/inkdesk/internal/service/appservice";
import * as DeployService from "../../bindings/github.com/alan22333/inkdesk/internal/service/deployservice";
import * as PostService from "../../bindings/github.com/alan22333/inkdesk/internal/service/postservice";
import type {
  DeployStatus,
  FileChange,
  VerifyResult,
  VerifyTarget,
} from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import type { Branch, CommitDetail, Patch } from "../../bindings/github.com/alan22333/inkdesk/internal/git/models";
import { showError } from "../actions";
import { ConflictDialog } from "../components/ConflictDialog";
import { ErrorBox } from "../components/ErrorBox";
import { HealthDialog } from "../components/HealthDialog";
import { Modal } from "../components/Modal";
import {
  diffIsStaged,
  diffLineKind,
  fileKind,
  formatCommitDate,
  hasUnstaged,
  shortHash,
  suggestCommitMessage,
  type DiffLineKind,
  type FileKind,
} from "../lib/deploy";
import { errorInfo, type ErrorInfo } from "../lib/errors";
import { badge, btn, btnGhost, btnPrimary, card, iconBtn, inputBase, linkBtn } from "../lib/ui";
import { useApp } from "../store";

interface DiffState {
  staged: boolean;
  loading: boolean;
  patch?: Patch;
  error?: ErrorInfo;
}

interface Notice {
  text: string;
  detail?: string;
  showSite?: boolean;
}

interface DetailState {
  loading: boolean;
  detail?: CommitDetail;
  error?: ErrorInfo;
}

const LETTER: Record<FileKind, string> = {
  new: "A",
  modified: "M",
  deleted: "D",
  renamed: "R",
  untracked: "?",
  conflict: "U",
  typechange: "T",
  other: "·",
};

const KIND_CLASS: Record<FileKind, string> = {
  new: "bg-ok-soft text-ok",
  untracked: "bg-ok-soft text-ok",
  modified: "bg-warn-soft text-warn",
  deleted: "bg-danger-soft text-danger",
  conflict: "bg-danger-soft text-danger",
  renamed: "bg-accent-soft text-accent",
  typechange: "bg-warn-soft text-warn",
  other: "bg-code text-muted",
};

const LINE_CLASS: Record<DiffLineKind, string> = {
  add: "diff-add",
  del: "diff-del",
  hunk: "diff-hunk",
  meta: "diff-meta",
  ctx: "",
};

export default function DeployPage() {
  const { t, i18n } = useTranslation();
  const site = useApp((s) => s.site);
  const toast = useApp((s) => s.toast);

  const [status, setStatus] = useState<DeployStatus | null>(null);
  const [err, setErr] = useState<ErrorInfo | null>(null);
  const [actionErr, setActionErr] = useState<ErrorInfo | null>(null);
  const [notice, setNotice] = useState<Notice | null>(null);
  const [busy, setBusy] = useState<string | null>(null);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [expanded, setExpanded] = useState<Set<string>>(new Set());
  const [diffs, setDiffs] = useState<Record<string, DiffState>>({});
  const [message, setMessage] = useState("");
  const [branchesOpen, setBranchesOpen] = useState(false);
  const [branches, setBranches] = useState<Branch[] | null>(null);
  const [branchErr, setBranchErr] = useState<ErrorInfo | null>(null);
  const [branchBusy, setBranchBusy] = useState<string | null>(null);
  const [openCommit, setOpenCommit] = useState<string | null>(null);
  const [commitDetails, setCommitDetails] = useState<Record<string, DetailState>>({});
  const [busySeconds, setBusySeconds] = useState(0);
  const [conflictOpen, setConflictOpen] = useState(false);
  const [healthOpen, setHealthOpen] = useState(false);
  const [verify, setVerify] = useState<{ targets: VerifyTarget[]; results: VerifyResult[] } | null>(null);
  const [verifyBusy, setVerifyBusy] = useState(false);
  const [verifyErr, setVerifyErr] = useState<ErrorInfo | null>(null);
  const [verifyNoSite, setVerifyNoSite] = useState(false);
  const verifySeq = useRef(0);
  const lastVerifyPaths = useRef<string[]>([]);

  useEffect(() => {
    if (!busy) {
      setBusySeconds(0);
      return;
    }
    const start = Date.now();
    const id = window.setInterval(() => {
      setBusySeconds(Math.floor((Date.now() - start) / 1000));
    }, 500);
    return () => window.clearInterval(id);
  }, [busy]);

  const manualMsgRef = useRef(false);

  const applyStatus = useCallback((st: DeployStatus) => {
    setStatus(st);
    setErr(null);
    setSelected((prev) => new Set([...prev].filter((p) => (st.files ?? []).some((f) => f.path === p))));
    setExpanded(new Set());
    setDiffs({});
  }, []);

  const load = useCallback(async () => {
    try {
      applyStatus(await DeployService.Status());
    } catch (e) {
      setErr(errorInfo(e));
    }
  }, [applyStatus]);

  useEffect(() => {
    void load();
  }, [load]);

  // A different site starts with a fresh commit message and no manual override.
  useEffect(() => {
    manualMsgRef.current = false;
    setMessage("");
  }, [site?.root]);

  // Keep the commit message suggestion in sync with the files that will actually be committed.
  useEffect(() => {
    if (!status || !status.isRepo || !site) return;
    if (manualMsgRef.current) return;
    const changed = status.files ?? [];
    const staged = changed.filter((f) => f.staged);
    const targets = staged.length > 0 ? staged : changed;
    setMessage(targets.length > 0 ? suggestCommitMessage(targets, site.paths, i18n.language) : "");
  }, [status, site, i18n.language]);

  const files = status?.files ?? [];
  const commits = status?.commits ?? [];
  const allSelected = files.length > 0 && files.every((f) => selected.has(f.path));
  const stagedCount = files.filter((f) => f.staged).length;
  const selectedStaged = files.filter((f) => selected.has(f.path) && f.staged).length;
  const unstagedCount = files.filter(hasUnstaged).length;
  const allRef = useRef<HTMLInputElement>(null);
  useEffect(() => {
    if (allRef.current) allRef.current.indeterminate = selected.size > 0 && !allSelected;
  }, [selected, allSelected]);

  const toggleAll = () => {
    if (allSelected) setSelected(new Set());
    else setSelected(new Set(files.map((f) => f.path)));
  };

  const toggleSelect = (path: string) => {
    setSelected((prev) => {
      const n = new Set(prev);
      if (n.has(path)) n.delete(path);
      else n.add(path);
      return n;
    });
  };

  const toggleDiff = async (f: FileChange) => {
    if (expanded.has(f.path)) {
      setExpanded((prev) => {
        const n = new Set(prev);
        n.delete(f.path);
        return n;
      });
      return;
    }
    setExpanded((prev) => new Set(prev).add(f.path));
    const staged = diffIsStaged(f);
    setDiffs((prev) => ({ ...prev, [f.path]: { staged, loading: true } }));
    try {
      const patch = await DeployService.Diff(f.path, staged);
      setDiffs((prev) => ({ ...prev, [f.path]: { staged, loading: false, patch } }));
    } catch (e) {
      setDiffs((prev) => ({
        ...prev,
        [f.path]: { staged, loading: false, error: errorInfo(e) },
      }));
    }
  };

  const stagePaths = async (paths: string[]) => {
    if (busy || paths.length === 0) return;
    setBusy("stage");
    setActionErr(null);
    setNotice(null);
    try {
      applyStatus(await DeployService.Stage(paths));
    } catch (e) {
      setActionErr(errorInfo(e));
    } finally {
      setBusy(null);
    }
  };

  const unstagePaths = async (paths: string[]) => {
    if (busy || paths.length === 0) return;
    setBusy("unstage");
    setActionErr(null);
    setNotice(null);
    try {
      applyStatus(await DeployService.Unstage(paths));
    } catch (e) {
      setActionErr(errorInfo(e));
    } finally {
      setBusy(null);
    }
  };

  const doCommit = async () => {
    const msg = message.trim();
    if (!msg || busy || stagedCount === 0) return;
    setBusy("commit");
    setActionErr(null);
    setNotice(null);
    try {
      const sha = await DeployService.Commit(msg);
      setNotice({ text: t("deploy.committed", { sha: shortHash(sha) }) });
      manualMsgRef.current = false;
      setMessage("");
      await load();
    } catch (e) {
      setActionErr(errorInfo(e));
    } finally {
      setBusy(null);
    }
  };

  const runVerify = useCallback(
    async (paths: string[]) => {
      const root = (site?.siteUrl ?? "").trim().replace(/\/+$/, "");
      const seq = ++verifySeq.current;
      lastVerifyPaths.current = paths;
      setVerifyErr(null);
      setVerifyNoSite(false);
      if (!root) {
        setVerify(null);
        setVerifyNoSite(true);
        return;
      }
      setVerifyBusy(true);
      try {
        const targets: VerifyTarget[] = [
          { label: t("deploy.verifySite"), url: `${root}/`, title: "" },
        ];
        const seen = new Set<string>();
        if (paths.length > 0) {
          const list = (await PostService.List()) ?? [];
          const byPath = new Map(list.map((p) => [p.path, p]));
          for (const path of paths) {
            const p = byPath.get(path);
            if (!p || !p.url || p.page || p.draft) continue;
            const url = /^https?:\/\//i.test(p.url)
              ? p.url
              : `${root}${p.url.startsWith("/") ? "" : "/"}${p.url}`;
            if (seen.has(url)) continue;
            seen.add(url);
            targets.push({ label: p.title || p.path, url, title: p.title || "" });
          }
        }
        const results = (await AppService.VerifyURLs(targets)) ?? [];
        if (seq === verifySeq.current) setVerify({ targets, results });
      } catch (e) {
        if (seq === verifySeq.current) setVerifyErr(errorInfo(e));
      } finally {
        if (seq === verifySeq.current) setVerifyBusy(false);
      }
    },
    [site?.siteUrl, t]
  );

  const doPush = async () => {
    if (busy) return;
    setBusy("push");
    setActionErr(null);
    setNotice(null);
    try {
      const out = await DeployService.Push();
      setNotice({
        text: t("deploy.pushed"),
        detail: out.trim() || undefined,
        showSite: true,
      });
      const st = await DeployService.Status();
      applyStatus(st);
      let pushed: string[] = [];
      const head = (st.commits ?? [])[0]?.hash;
      if (head) {
        try {
          const detail = await DeployService.CommitDetail(head);
          pushed = detail?.files ?? [];
        } catch {
          // Verification still checks the site root when the commit cannot be read.
        }
      }
      void runVerify(pushed);
    } catch (e) {
      setActionErr(errorInfo(e));
    } finally {
      setBusy(null);
    }
  };

  const doFetch = async () => {
    if (busy) return;
    setBusy("fetch");
    setActionErr(null);
    setNotice(null);
    try {
      await DeployService.Fetch();
      setNotice({ text: t("deploy.fetched") });
      await load();
    } catch (e) {
      setActionErr(errorInfo(e));
    } finally {
      setBusy(null);
    }
  };

  const doPull = async () => {
    if (busy) return;
    setBusy("pull");
    setActionErr(null);
    setNotice(null);
    try {
      const out = await DeployService.Pull();
      setNotice({ text: t("deploy.pulled"), detail: out.trim() || undefined });
      await load();
    } catch (e) {
      setActionErr(errorInfo(e));
    } finally {
      setBusy(null);
    }
  };

  const doSync = async () => {
    if (busy) return;
    setBusy("sync");
    setActionErr(null);
    setNotice(null);
    try {
      const res = await DeployService.Sync();
      applyStatus(res.status);
      if (res.pulled) {
        setNotice({ text: t("deploy.syncedPulled") });
      } else if (!res.diverged) {
        setNotice({ text: t("deploy.syncedClean") });
      }
    } catch (e) {
      setActionErr(errorInfo(e));
    } finally {
      setBusy(null);
    }
  };

  const openBranches = async () => {
    setBranchesOpen(true);
    setBranches(null);
    setBranchErr(null);
    try {
      setBranches((await DeployService.Branches()) ?? []);
    } catch (e) {
      setBranchErr(errorInfo(e));
      setBranches([]);
    }
  };

  const switchBranch = async (name: string) => {
    if (branchBusy) return;
    setBranchBusy(name);
    setBranchErr(null);
    try {
      const st = await DeployService.SwitchBranch(name);
      applyStatus(st);
      setBranchesOpen(false);
      manualMsgRef.current = false;
      setMessage("");
      setNotice({ text: t("deploy.switched", { name }) });
    } catch (e) {
      setBranchErr(errorInfo(e));
    } finally {
      setBranchBusy(null);
    }
  };

  const toggleCommit = async (hash: string) => {
    if (openCommit === hash) {
      setOpenCommit(null);
      return;
    }
    setOpenCommit(hash);
    if (commitDetails[hash]?.detail) return;
    setCommitDetails((prev) => ({ ...prev, [hash]: { loading: true } }));
    try {
      const detail = await DeployService.CommitDetail(hash);
      setCommitDetails((prev) => ({ ...prev, [hash]: { loading: false, detail } }));
    } catch (e) {
      setCommitDetails((prev) => ({ ...prev, [hash]: { loading: false, error: errorInfo(e) } }));
    }
  };

  const restoreCommitFile = async (hash: string, path: string) => {
    try {
      await DeployService.RestoreFileFromCommit(hash, path);
      toast("info", t("deploy.restoredFile", { path }));
      await load();
    } catch (e) {
      setActionErr(errorInfo(e));
    }
  };

  const renderContent = () => {
    if (err) {
      return (
        <div>
          <ErrorBox info={err} />
          <button type="button" className={`${btn} mt-3`} onClick={() => void load()}>
            {t("common.retry")}
          </button>
        </div>
      );
    }
    if (!status) {
      return (
        <div className="flex h-40 items-center justify-center text-[13px] text-faint">
          {t("deploy.loading")}
        </div>
      );
    }
    if (!status.isRepo) {
      return (
        <div className={`${card} px-5 py-6 text-[13px] leading-relaxed text-muted`}>
          <div className="mb-1 font-medium text-ink">{t("deploy.notRepoTitle")}</div>
          {t("deploy.notRepoBody")}
        </div>
      );
    }

    return (
      <>
        {actionErr && <ErrorBox info={actionErr} className="mb-4" />}
        {notice && (
          <div className="mb-4 rounded-xl border border-ok/40 bg-ok-soft px-4 py-3 text-[13px]">
            <div className="flex items-center gap-2 font-medium text-ok">
              <Check size={15} />
              {notice.text}
            </div>
            {notice.detail && (
              <pre className="mt-2 max-h-32 overflow-auto whitespace-pre-wrap break-words font-mono text-[11px] leading-relaxed text-muted">
                {notice.detail}
              </pre>
            )}
            {notice.showSite && site?.siteUrl && (
              <div className="mt-2 flex flex-wrap items-center gap-4">
                <button
                  type="button"
                  className={linkBtn}
                  onClick={() => void Browser.OpenURL(site.siteUrl)}
                >
                  <ExternalLink size={13} />
                  {t("deploy.openSite")}
                </button>
                {/netlify/i.test(site.siteUrl) && (
                  <button
                    type="button"
                    className={linkBtn}
                    onClick={() => void Browser.OpenURL("https://app.netlify.com/")}
                  >
                    <ExternalLink size={13} />
                    {t("deploy.openNetlify")}
                  </button>
                )}
              </div>
            )}
          </div>
        )}

        {(verify || verifyBusy || verifyErr || verifyNoSite) && (
          <div className="mb-4 rounded-xl border border-line bg-raised px-4 py-3 text-[12.5px]">
            <div className="flex items-center gap-2 font-medium text-ink">
              <Globe size={15} className="text-accent" />
              {t("deploy.verifyTitle")}
              {verifyBusy && <LoaderCircle size={13} className="animate-spin text-muted" />}
              <button
                type="button"
                className={`${iconBtn} ml-auto h-7 w-7`}
                title={t("deploy.verifyRetry")}
                aria-label={t("deploy.verifyRetry")}
                disabled={verifyBusy}
                onClick={() => void runVerify(lastVerifyPaths.current)}
              >
                <RefreshCw size={13} />
              </button>
            </div>
            {verifyNoSite && (
              <div className="mt-1.5 text-[12px] leading-relaxed text-warn">
                {t("deploy.verifyNoSite")}
              </div>
            )}
            {verifyErr && <ErrorBox info={verifyErr} className="mt-2" />}
            {verify?.results.map((r, i) => {
              const target = r.finalUrl || r.url;
              return (
                <div key={`${r.url}-${i}`} className="mt-2.5 flex items-start gap-2">
                  {r.ok ? (
                    <CircleCheck size={15} className="mt-0.5 shrink-0 text-ok" />
                  ) : (
                    <CircleX size={15} className="mt-0.5 shrink-0 text-danger" />
                  )}
                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-x-2 gap-y-0.5">
                      <span className="font-medium text-ink">{r.label}</span>
                      <span
                        className={`${badge} tabular-nums ${
                          r.ok ? "bg-ok-soft text-ok" : "bg-danger-soft text-danger"
                        }`}
                      >
                        {r.status || "—"}
                      </span>
                      {r.titleMatch && (
                        <span className="text-[11px] text-ok">{t("deploy.verifyTitleMatch")}</span>
                      )}
                      <span className="text-[11px] tabular-nums text-faint">{r.elapsedMs} ms</span>
                    </div>
                    <button
                      type="button"
                      className="mt-0.5 block max-w-full truncate text-left font-mono text-[11px] text-muted hover:text-accent hover:underline"
                      title={target}
                      onClick={() => {
                        if (/^https?:\/\//i.test(target)) void Browser.OpenURL(target);
                      }}
                    >
                      {target}
                    </button>
                    {r.finalUrl && r.finalUrl !== r.url && (
                      <div className="text-[11px] text-faint">{t("deploy.verifyRedirected")}</div>
                    )}
                    {!r.ok && (
                      <div className="mt-0.5 text-[11.5px] text-danger" title={r.error}>
                        {r.errorCode === "http"
                          ? t("deploy.verifyHttp", { status: r.status })
                          : r.errorCode === "title"
                            ? t("deploy.verifyTitleMismatch")
                            : r.errorCode === "timeout"
                              ? t("deploy.verifyTimeout")
                              : r.errorCode === "invalid"
                                ? t("deploy.verifyInvalid")
                                : r.errorCode === "network"
                                  ? t("deploy.verifyNetwork")
                                  : t("deploy.verifyFailed")}
                      </div>
                    )}
                  </div>
                </div>
              );
            })}
          </div>
        )}

        {status.detached && (
          <div className="mb-4 rounded-lg border border-warn/40 bg-warn-soft px-3 py-2 text-[12px] text-warn">
            {t("deploy.detachedNote")}
          </div>
        )}
        {status.unborn && (
          <div className="mb-4 rounded-lg border border-warn/40 bg-warn-soft px-3 py-2 text-[12px] text-warn">
            {t("deploy.unbornNote")}
          </div>
        )}
        {status.behind > 0 && status.ahead === 0 && (
          <div className="mb-4 rounded-lg border border-warn/40 bg-warn-soft px-3 py-2 text-[12px] text-warn">
            {t("deploy.behindNote", { n: status.behind })}
          </div>
        )}
        {status.behind > 0 && status.ahead > 0 && (
          <div className="mb-4 rounded-lg border border-warn/40 bg-warn-soft px-3 py-2 text-[12px] text-warn">
            {t("deploy.divergedNote", { ahead: status.ahead, behind: status.behind })}
          </div>
        )}

        {files.some((f) => fileKind(f) === "conflict") && (
          <div className="mb-4 rounded-xl border border-danger/40 bg-danger-soft px-4 py-3 text-[12.5px] leading-relaxed text-danger">
            <div className="font-medium">{t("deploy.conflictTitle")}</div>
            <div className="mt-1 text-muted">{t("deploy.conflictBody")}</div>
            <div className="mt-2 flex flex-wrap gap-2">
              <button
                type="button"
                className={`${btnPrimary} text-[12px]`}
                onClick={() => setConflictOpen(true)}
              >
                {t("conflict.openResolver")}
              </button>
              <button
                type="button"
                className={`${btn} border-danger/40 text-[12px]`}
                onClick={() => {
                  const f = files.find((x) => fileKind(x) === "conflict");
                  if (f) void AppService.OpenExternalFile(f.path).catch(showError);
                }}
              >
                <ExternalLink size={13} />
                {t("deploy.conflictOpen")}
              </button>
              <button
                type="button"
                className={`${btn} border-danger/40 text-[12px]`}
                onClick={() => {
                  const f = files.find((x) => fileKind(x) === "conflict");
                  if (f) void AppService.RevealPath(f.path).catch(showError);
                }}
              >
                {t("deploy.conflictReveal")}
              </button>
            </div>
          </div>
        )}

        <section className={`${card} mb-4`}>
          <div className="flex flex-wrap items-center gap-2 border-b border-line px-4 py-2">
            <input
              ref={allRef}
              type="checkbox"
              checked={allSelected}
              onChange={toggleAll}
              disabled={files.length === 0}
              aria-label={t("deploy.changes")}
              className="h-4 w-4 cursor-pointer"
            />
            <span className="text-[12px] font-medium text-muted">{t("deploy.changes")}</span>
            <span className="text-[12px] text-faint">
              {t("deploy.filesCount", { n: files.length })}
            </span>
            <div className="ml-auto flex flex-wrap items-center gap-2">
              <button
                type="button"
                className={btn}
                onClick={() => void stagePaths([...selected])}
                disabled={busy !== null || selected.size === 0}
              >
                <Plus size={14} />
                {t("deploy.stage")}
              </button>
              <button
                type="button"
                className={btn}
                onClick={() =>
                  void unstagePaths(
                    files.filter((f) => selected.has(f.path) && f.staged).map((f) => f.path)
                  )
                }
                disabled={busy !== null || selectedStaged === 0}
              >
                {t("deploy.unstage")}
              </button>
              <button
                type="button"
                className={btn}
                onClick={() =>
                  void stagePaths(files.filter(hasUnstaged).map((f) => f.path))
                }
                disabled={busy !== null || unstagedCount === 0}
              >
                {t("deploy.stageAll")}
              </button>
            </div>
          </div>

          {files.length === 0 ? (
            <div className="flex flex-col items-center gap-2 px-4 py-10 text-center text-[13px] text-faint">
              <CircleCheck size={24} strokeWidth={1.5} className="text-ok/70" />
              <span>{t("deploy.clean")}</span>
            </div>
          ) : (
            files.map((f) => {
              const kind = fileKind(f);
              const diff = diffs[f.path];
              const isOpen = expanded.has(f.path);
              return (
                <div key={f.path} className="border-b border-line last:border-b-0">
                  <div className="grid grid-cols-[auto_auto_minmax(0,1fr)_auto_auto_auto] items-center gap-3 px-4 py-2 text-[12px] hover:bg-hover">
                    <input
                      type="checkbox"
                      checked={selected.has(f.path)}
                      onChange={() => toggleSelect(f.path)}
                      aria-label={f.path}
                      className="h-4 w-4 cursor-pointer"
                    />
                    <span
                      className={`${badge} w-[22px] justify-center font-mono ${KIND_CLASS[kind]}`}
                      title={t(`deploy.kind.${kind}`)}
                    >
                      {LETTER[kind]}
                    </span>
                    <div className="min-w-0">
                      <div className="truncate font-mono text-[12px]" title={f.path}>
                        {f.oldPath && <span className="text-faint">{f.oldPath} → </span>}
                        {f.path}
                      </div>
                      {f.staged && (
                        <div className="mt-0.5 text-[10.5px] text-ok">
                          {hasUnstaged(f) ? t("deploy.partlyStaged") : t("deploy.staged")}
                        </div>
                      )}
                    </div>
                    <span className="text-[11px] tabular-nums text-ok">+{f.added}</span>
                    <span className="text-[11px] tabular-nums text-danger">-{f.deleted}</span>
                    <button
                      type="button"
                      className={iconBtn}
                      title={t("deploy.diff")}
                      onClick={() => void toggleDiff(f)}
                    >
                      {isOpen ? <ChevronUp size={15} /> : <ChevronDown size={15} />}
                    </button>
                  </div>
                  {isOpen && (
                    <div className="border-t border-line bg-paper">
                      {!diff || diff.loading ? (
                        <div className="px-4 py-3 text-[12px] text-faint">
                          {t("deploy.diffLoading")}
                        </div>
                      ) : diff.error ? (
                        <ErrorBox info={diff.error} className="m-3" />
                      ) : diff.patch?.binary ? (
                        <div className="px-4 py-3 text-[12px] text-faint">
                          {t("deploy.binary")}
                        </div>
                      ) : diff.patch && diff.patch.text ? (
                        <div>
                          <div className="px-4 pt-2 text-[11px] text-faint">
                            {diff.staged ? t("deploy.diffStaged") : t("deploy.diffUnstaged")}
                            {diff.patch.truncated && ` · ${t("deploy.diffTruncated")}`}
                          </div>
                          <div className="diff-text my-1">
                            {diff.patch.text.split("\n").map((ln, i) => (
                              <div
                                key={i}
                                className={`diff-line ${LINE_CLASS[diffLineKind(ln)]}`}
                              >
                                {ln || " "}
                              </div>
                            ))}
                          </div>
                        </div>
                      ) : (
                        <div className="px-4 py-3 text-[12px] text-faint">
                          {t("deploy.diffEmpty")}
                        </div>
                      )}
                    </div>
                  )}
                </div>
              );
            })
          )}
        </section>

        <section className={`${card} mb-4 p-4`}>
          <div className="mb-2 flex items-center gap-2">
            <h2 className="text-[13px] font-semibold">{t("deploy.commitTitle")}</h2>
            <span className="text-[12px] text-faint">
              {t("deploy.stagedCount", { n: stagedCount })}
            </span>
            <button
              type="button"
              className={`${btnGhost} ml-auto`}
              onClick={() => {
                const staged = files.filter((f) => f.staged);
                manualMsgRef.current = false;
                setMessage(suggestCommitMessage(staged.length > 0 ? staged : files, site!.paths, i18n.language));
              }}
            >
              <Sparkles size={14} />
              {t("deploy.suggest")}
            </button>
          </div>
          <div className="flex items-center gap-2">
            <input
              value={message}
              onChange={(e) => {
                setMessage(e.target.value);
                manualMsgRef.current = e.target.value.trim() !== "";
              }}
              onKeyDown={(e) => {
                if (e.key === "Enter") void doCommit();
              }}
              placeholder={t("deploy.messagePlaceholder")}
              className={`${inputBase} min-w-0 flex-1`}
            />
            <button
              type="button"
              className={`${btnPrimary} shrink-0`}
              onClick={() => void doCommit()}
              disabled={busy !== null || !message.trim() || stagedCount === 0}
            >
              {busy === "commit" ? (
                <LoaderCircle size={14} className="animate-spin" />
              ) : (
                <Check size={15} />
              )}
              {t("deploy.commit")}
            </button>
          </div>
          {stagedCount === 0 && files.length > 0 && (
            <p className="mt-2 text-[11px] text-faint">{t("deploy.stageFirst")}</p>
          )}
        </section>

        <section className={`${card} mb-4`}>
          <div className="border-b border-line px-4 py-2 text-[12px] font-medium text-muted">
            {t("deploy.recentCommits")}
          </div>
          {commits.length === 0 ? (
            <div className="px-4 py-4 text-[12px] text-faint">{t("deploy.noCommits")}</div>
          ) : (
            commits.map((c) => {
              const open = openCommit === c.hash;
              const ds = commitDetails[c.hash];
              return (
                <div key={c.hash} className="border-b border-line last:border-b-0">
                  <button
                    type="button"
                    className="flex w-full items-center gap-3 px-4 py-2 text-left text-[12px] transition-colors hover:bg-hover"
                    onClick={() => void toggleCommit(c.hash)}
                  >
                    <span className="shrink-0 rounded bg-code px-1.5 py-0.5 font-mono text-[11px] text-muted">
                      {shortHash(c.hash)}
                    </span>
                    <span className="min-w-0 flex-1 truncate">{c.subject}</span>
                    <span className="shrink-0 text-[11px] text-faint">
                      {c.author} · {formatCommitDate(c.date)}
                    </span>
                    {open ? (
                      <ChevronUp size={14} className="shrink-0 text-faint" />
                    ) : (
                      <ChevronDown size={14} className="shrink-0 text-faint" />
                    )}
                  </button>
                  {open && (
                    <div className="border-t border-line bg-paper px-4 py-3">
                      {!ds || ds.loading ? (
                        <div className="flex items-center gap-2 text-[12px] text-faint">
                          <LoaderCircle size={13} className="animate-spin" />
                          {t("deploy.commitLoading")}
                        </div>
                      ) : ds.error ? (
                        <ErrorBox info={ds.error} />
                      ) : ds.detail ? (
                        <div className="space-y-3">
                          <div className="space-y-1.5">
                            {(ds.detail.files ?? []).map((path) => (
                              <div key={path} className="flex items-center gap-2 text-[12px]">
                                <code className="min-w-0 flex-1 truncate font-mono">{path}</code>
                                <button
                                  type="button"
                                  className={`${btn} px-2 py-0.5 text-[11.5px]`}
                                  title={t("deploy.restoreFileHint")}
                                  onClick={() => void restoreCommitFile(c.hash, path)}
                                >
                                  {t("deploy.restoreFile")}
                                </button>
                              </div>
                            ))}
                          </div>
                          {ds.detail.patch && (
                            <div>
                              <div className="mb-1 text-[11px] text-faint">
                                {t("deploy.commitPatch")}
                                {ds.detail.truncated && ` · ${t("deploy.diffTruncated")}`}
                              </div>
                              <div className="diff-text max-h-[260px] overflow-auto rounded-lg border border-line">
                                {ds.detail.patch.split("\n").map((ln, i) => (
                                  <div key={i} className={`diff-line ${LINE_CLASS[diffLineKind(ln)]}`}>
                                    {ln || " "}
                                  </div>
                                ))}
                              </div>
                            </div>
                          )}
                        </div>
                      ) : null}
                    </div>
                  )}
                </div>
              );
            })
          )}
        </section>

        <p className="text-[11.5px] leading-relaxed text-faint">{t("deploy.netlifyNote")}</p>
      </>
    );
  };

  return (
    <div className="flex h-full min-h-0 flex-col">
      <header className="flex flex-wrap items-center gap-2 px-6 pb-3 pt-1">
        <h1 className="text-[18px] font-semibold">{t("deploy.title")}</h1>
        {status?.isRepo && (
          <div className="flex items-center gap-2 text-[12px] text-muted">
            <button
              type="button"
              className="inline-flex items-center gap-1 rounded-md bg-code px-2 py-0.5 font-mono transition-colors hover:bg-hover"
              title={t("deploy.branches")}
              onClick={() => void openBranches()}
            >
              <GitBranch size={12} />
              {status.branch || "—"}
              <ChevronDown size={11} className="text-faint" />
            </button>
            {status.upstream && (
              <span className="font-mono text-[11px] text-faint">→ {status.upstream}</span>
            )}
            {status.ahead > 0 && (
              <span className={`${badge} bg-ok-soft text-ok`}>↑ {status.ahead}</span>
            )}
            {status.behind > 0 && (
              <span className={`${badge} bg-warn-soft text-warn`}>↓ {status.behind}</span>
            )}
            {status.detached && (
              <span className={`${badge} bg-warn-soft text-warn`}>{t("deploy.detached")}</span>
            )}
            {status.unborn && (
              <span className={`${badge} bg-warn-soft text-warn`}>{t("deploy.unborn")}</span>
            )}
          </div>
        )}
        <div className="ml-auto flex items-center gap-2">
          <button
            type="button"
            className={btn}
            title={t("deploy.syncHint")}
            onClick={() => void doSync()}
            disabled={busy !== null || !status?.isRepo || status.detached || status.unborn}
          >
            {busy === "sync" ? (
              <LoaderCircle size={14} className="animate-spin" />
            ) : (
              <RefreshCw size={14} />
            )}
            {busy === "sync" ? t("deploy.syncing") : t("deploy.sync")}
          </button>
          <button
            type="button"
            className={btn}
            title={t("deploy.fetchHint")}
            onClick={() => void doFetch()}
            disabled={busy !== null || !status?.isRepo}
          >
            {busy === "fetch" ? (
              <LoaderCircle size={14} className="animate-spin" />
            ) : (
              <ArrowDownToLine size={14} />
            )}
            {t("deploy.fetch")}
          </button>
          <button
            type="button"
            className={btn}
            title={t("deploy.pullHint")}
            onClick={() => void doPull()}
            disabled={busy !== null || !status?.isRepo || status.detached || status.unborn}
          >
            {busy === "pull" ? (
              <LoaderCircle size={14} className="animate-spin" />
            ) : (
              <GitMerge size={14} />
            )}
            {busy === "pull" ? t("deploy.pulling") : t("deploy.pull")}
          </button>
          <button
            type="button"
            className={iconBtn}
            title={t("health.button")}
            aria-label={t("health.button")}
            onClick={() => setHealthOpen(true)}
            disabled={busy !== null}
          >
            <ShieldCheck size={15} />
          </button>
          <button
            type="button"
            className={iconBtn}
            title={t("deploy.verifyHint")}
            aria-label={t("deploy.verify")}
            onClick={() => void runVerify(lastVerifyPaths.current)}
            disabled={verifyBusy}
          >
            {verifyBusy ? (
              <LoaderCircle size={15} className="animate-spin" />
            ) : (
              <Globe size={15} />
            )}
          </button>
          <button
            type="button"
            className={iconBtn}
            title={t("deploy.refresh")}
            onClick={() => void load()}
            disabled={busy !== null}
          >
            <RefreshCw size={15} />
          </button>
          <button
            type="button"
            className={btnPrimary}
            onClick={() => void doPush()}
            disabled={busy !== null || !status?.isRepo}
          >
            {busy === "push" ? (
              <LoaderCircle size={14} className="animate-spin" />
            ) : (
              <ArrowUpToLine size={14} />
            )}
            {busy === "push"
              ? t("deploy.pushing", { seconds: busySeconds })
              : t("deploy.push")}
          </button>
        </div>
      </header>

      <div className="min-h-0 flex-1 overflow-auto px-6 pb-6">{renderContent()}</div>
      {healthOpen && <HealthDialog onClose={() => setHealthOpen(false)} />}
      {conflictOpen && (
        <ConflictDialog
          paths={files.filter((f) => fileKind(f) === "conflict").map((f) => f.path)}
          onClose={() => setConflictOpen(false)}
          onResolved={(st) => {
            applyStatus(st);
            void load();
          }}
        />
      )}
      {branchesOpen && (
        <Modal title={t("deploy.branchesTitle")} onClose={() => setBranchesOpen(false)} width={520}>
          <p className="text-[12px] leading-relaxed text-muted">{t("deploy.branchesDesc")}</p>
          {branchErr && <ErrorBox info={branchErr} className="mt-3" />}
          <div className="mt-3 max-h-[300px] overflow-auto rounded-lg border border-line">
            {branches === null ? (
              <div className="flex h-20 items-center justify-center gap-2 text-[12px] text-faint">
                <LoaderCircle size={14} className="animate-spin" />
                {t("deploy.branchesLoading")}
              </div>
            ) : branches.length === 0 ? (
              <div className="px-4 py-6 text-center text-[12px] text-faint">
                {t("deploy.branchesEmpty")}
              </div>
            ) : (
              branches.map((b) => (
                <div
                  key={b.name}
                  className="flex items-center gap-3 border-b border-line px-3 py-2 text-[12px] last:border-b-0"
                >
                  <GitBranch size={13} className="shrink-0 text-faint" />
                  <div className="min-w-0 flex-1">
                    <div className="truncate font-mono">{b.name}</div>
                    {b.upstream && (
                      <div className="truncate font-mono text-[10.5px] text-faint">→ {b.upstream}</div>
                    )}
                  </div>
                  {b.current ? (
                    <span className={`${badge} bg-accent-soft text-accent`}>{t("deploy.currentBranch")}</span>
                  ) : (
                    <button
                      type="button"
                      className={`${btn} px-2.5 py-1 text-[12px]`}
                      disabled={branchBusy !== null}
                      onClick={() => void switchBranch(b.name)}
                    >
                      {branchBusy === b.name && <LoaderCircle size={13} className="animate-spin" />}
                      {t("deploy.switchBranch")}
                    </button>
                  )}
                </div>
              ))
            )}
          </div>
          <div className="mt-4 flex justify-end">
            <button type="button" className={btn} onClick={() => setBranchesOpen(false)}>
              {t("common.close")}
            </button>
          </div>
        </Modal>
      )}
    </div>
  );
}
