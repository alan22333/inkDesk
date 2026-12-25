import { useCallback, useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import {
  BookOpenText,
  CalendarClock,
  CalendarDays,
  ChartColumn,
  ChevronLeft,
  ChevronRight,
  FileClock,
  Flame,
  LoaderCircle,
  RefreshCw,
  TrendingUp,
} from "lucide-react";
import * as PostService from "../../bindings/github.com/alan22333/inkdesk/internal/service/postservice";
import type {
  Analytics,
  PostSummary,
  ScheduledPost,
} from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";
import { showError } from "../actions";
import { errorInfo, type ErrorInfo } from "../lib/errors";
import { niceAxis } from "../lib/chart";
import { card, iconBtn, btn } from "../lib/ui";
import { useApp } from "../store";

type Metric = "posts" | "words";

function parseDate(s: string | undefined): Date | null {
  if (!s) return null;
  const m = /^(\d{4})-(\d{2})-(\d{2})(?:[ T](\d{2}):(\d{2})(?::(\d{2}))?)?/.exec(s.trim());
  if (!m) return null;
  return new Date(
    Number(m[1]),
    Number(m[2]) - 1,
    Number(m[3]),
    Number(m[4] ?? 0),
    Number(m[5] ?? 0),
    Number(m[6] ?? 0)
  );
}

function dateKey(d: Date): string {
  const p = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`;
}

function smoothPath(points: { x: number; y: number }[]): string {
  if (points.length === 0) return "";
  if (points.length === 1) return `M ${points[0].x} ${points[0].y}`;
  let d = `M ${points[0].x} ${points[0].y}`;
  for (let i = 0; i < points.length - 1; i++) {
    const p0 = points[Math.max(0, i - 1)];
    const p1 = points[i];
    const p2 = points[i + 1];
    const p3 = points[Math.min(points.length - 1, i + 2)];
    const c1x = p1.x + (p2.x - p0.x) / 6;
    const c1y = p1.y + (p2.y - p0.y) / 6;
    const c2x = p2.x - (p3.x - p1.x) / 6;
    const c2y = p2.y - (p3.y - p1.y) / 6;
    d += ` C ${c1x} ${c1y}, ${c2x} ${c2y}, ${p2.x} ${p2.y}`;
  }
  return d;
}

function KpiCard({
  icon: Icon,
  label,
  value,
  hint,
  tone,
}: {
  icon: typeof BookOpenText;
  label: string;
  value: string;
  hint: string;
  tone: "accent" | "ok" | "warn" | "muted";
}) {
  const toneCls = {
    accent: "bg-accent-soft text-accent",
    ok: "bg-ok-soft text-ok",
    warn: "bg-warn-soft text-warn",
    muted: "bg-code text-muted",
  }[tone];
  return (
    <div className={`${card} p-4`}>
      <div className="flex items-start gap-3">
        <div className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-lg ${toneCls}`}>
          <Icon size={17} strokeWidth={1.9} />
        </div>
        <div className="min-w-0">
          <div className="text-[11.5px] text-muted">{label}</div>
          <div className="mt-0.5 text-[24px] font-semibold leading-tight tabular-nums tracking-tight">
            {value}
          </div>
          <div className="mt-0.5 truncate text-[11px] text-faint">{hint}</div>
        </div>
      </div>
    </div>
  );
}

function TrendChart({ data, metric }: { data: Analytics; metric: Metric }) {
  const { t, i18n } = useTranslation();
  const months = data.monthly ?? [];
  const values = months.map((m) => (metric === "posts" ? m.posts : m.words));
  const max = Math.max(1, ...values);
  const axis = niceAxis(max);
  const yMax = axis.max;
  const yTicks = axis.ticks;
  const W = 760;
  const H = 240;
  const padX = 22;
  const padTop = 24;
  const padBottom = 34;
  const plotH = H - padTop - padBottom;
  const stepX = months.length > 1 ? (W - padX * 2) / (months.length - 1) : 0;
  const points = values.map((v, i) => ({
    x: padX + i * stepX,
    y: padTop + plotH - (v / yMax) * plotH,
  }));
  const path = smoothPath(points);
  const area = `${path} L ${points[points.length - 1]?.x ?? padX} ${padTop + plotH} L ${padX} ${padTop + plotH} Z`;
  const [hover, setHover] = useState<number | null>(null);
  const locale = i18n.language === "en" ? "en-US" : "zh-CN";
  const monthLabel = (m: string) => {
    const [y, mm] = m.split("-");
    const d = new Date(Number(y), Number(mm) - 1, 1);
    return d.toLocaleDateString(locale, { month: "short" });
  };
  const formatValue = (v: number) =>
    metric === "words" ? v.toLocaleString(locale) : String(v);

  const gridLines = Array.from({ length: yTicks }, (_, i) => (i + 1) / yTicks);
  return (
    <div className="relative">
      <svg viewBox={`0 0 ${W} ${H}`} className="w-full overflow-visible" role="img" aria-label={t("analytics.trendTitle")}>
        <defs>
          <linearGradient id="trend-fill" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="var(--accent)" stopOpacity="0.30" />
            <stop offset="100%" stopColor="var(--accent)" stopOpacity="0.01" />
          </linearGradient>
        </defs>
        {gridLines.map((g) => {
          const y = padTop + plotH - g * plotH;
          return (
            <g key={g}>
              <line x1={padX} x2={W - padX} y1={y} y2={y} stroke="var(--line)" strokeDasharray="3 5" />
              <text x={4} y={y + 3} fontSize="9.5" fill="var(--faint)">
                {formatValue(Math.round(yMax * g))}
              </text>
            </g>
          );
        })}
        <line x1={padX} x2={W - padX} y1={padTop + plotH} y2={padTop + plotH} stroke="var(--line)" />
        {points.length > 0 && (
          <>
            <path d={area} fill="url(#trend-fill)" />
            <path d={path} fill="none" stroke="var(--accent)" strokeWidth="2.2" strokeLinecap="round" />
          </>
        )}
        {points.map((p, i) => (
          <g key={months[i]?.month ?? i}>
            {hover === i && (
              <line
                x1={p.x}
                x2={p.x}
                y1={padTop}
                y2={padTop + plotH}
                stroke="var(--accent)"
                strokeOpacity="0.35"
                strokeDasharray="3 3"
              />
            )}
            <circle
              cx={p.x}
              cy={p.y}
              r={hover === i ? 4.5 : 2.8}
              fill="var(--raised)"
              stroke="var(--accent)"
              strokeWidth="2"
            />
            <rect
              x={p.x - stepX / 2}
              y={padTop}
              width={Math.max(stepX, 20)}
              height={plotH}
              fill="transparent"
              onMouseEnter={() => setHover(i)}
              onMouseLeave={() => setHover(null)}
            />
            {(i === 0 || i === months.length - 1 || i % 2 === 0) && (
              <text
                x={p.x}
                y={H - 10}
                textAnchor="middle"
                fontSize="10"
                fill="var(--faint)"
              >
                {monthLabel(months[i].month)}
              </text>
            )}
          </g>
        ))}
      </svg>
      {hover !== null && months[hover] && (
        <div
          className="pointer-events-none absolute top-1 z-10 -translate-x-1/2 rounded-lg border border-line bg-raised px-2.5 py-1.5 text-[11.5px] shadow-lg"
          style={{ left: `${(points[hover].x / W) * 100}%` }}
        >
          <div className="font-medium">{months[hover].month}</div>
          <div className="text-muted">
            {t("analytics.postsCount", { n: months[hover].posts })} ·{" "}
            {t("analytics.wordsCount", { n: months[hover].words.toLocaleString(locale) })}
          </div>
        </div>
      )}
    </div>
  );
}

function Heatmap({ data }: { data: Analytics }) {
  const { t, i18n } = useTranslation();
  const activity = useMemo(() => {
    const map = new Map<string, number>();
    for (const d of data.activity ?? []) map.set(d.date, d.count);
    return map;
  }, [data.activity]);
  const cells = useMemo(() => {
    const today = new Date();
    today.setHours(0, 0, 0, 0);
    const start = new Date(today);
    start.setDate(today.getDate() - today.getDay() - 51 * 7);
    const weeks: { key: string; date: Date; count: number; future: boolean; monthLabel: string }[][] = [];
    const monthNames: string[] = [];
    let lastMonth = -1;
    for (let w = 0; w < 52; w++) {
      const col: { key: string; date: Date; count: number; future: boolean; monthLabel: string }[] = [];
      for (let d = 0; d < 7; d++) {
        const date = new Date(start);
        date.setDate(start.getDate() + w * 7 + d);
        const key = dateKey(date);
        col.push({
          key,
          date,
          count: activity.get(key) ?? 0,
          future: date > today,
          monthLabel: "",
        });
      }
      const firstOfWeek = col[0].date;
      if (firstOfWeek.getMonth() !== lastMonth) {
        lastMonth = firstOfWeek.getMonth();
        monthNames.push(
          firstOfWeek.toLocaleDateString(i18n.language === "en" ? "en-US" : "zh-CN", { month: "short" })
        );
        col[0] = { ...col[0], monthLabel: monthNames[monthNames.length - 1] };
      }
      weeks.push(col);
    }
    return weeks;
  }, [activity, i18n.language]);
  const max = Math.max(1, ...Array.from(activity.values()));
  const level = (count: number) => {
    if (count <= 0) return "var(--code-bg)";
    const ratio = count / max;
    const pct = ratio > 0.75 ? 88 : ratio > 0.45 ? 66 : ratio > 0.2 ? 44 : 25;
    return `color-mix(in srgb, var(--accent) ${pct}%, var(--code-bg))`;
  };
  const locale = i18n.language === "en" ? "en-US" : "zh-CN";
  return (
    <div>
      <div className="flex flex-wrap items-center gap-2">
        <div className="flex items-center gap-1.5 rounded-full bg-accent-soft px-2.5 py-1 text-[11.5px] font-medium text-accent">
          <Flame size={13} />
          {t("analytics.currentStreak", { n: data.currentStreak })}
        </div>
        <span className="text-[11.5px] text-faint">
          {t("analytics.streaks", { longest: data.longestStreak, active: data.activeDays })}
        </span>
        <div className="ml-auto flex items-center gap-1 text-[10px] text-faint">
          {t("analytics.less")}
          {[0, 1, 2, 3, 4].map((l) => (
            <span
              key={l}
              className="inline-block h-[10px] w-[10px] rounded-[2px]"
              style={{ background: l === 0 ? "var(--code-bg)" : level(max * (l / 4)) }}
            />
          ))}
          {t("analytics.more")}
        </div>
      </div>
      <div className="mt-3 overflow-x-auto pb-1">
        <div className="flex gap-[3px]">
          <div className="mr-1 flex flex-col gap-[3px] pt-[15px] text-[9.5px] text-faint">
            <span className="h-[11px] leading-[11px]"> </span>
            <span className="h-[11px] leading-[11px]">Mon</span>
            <span className="h-[11px] leading-[11px]"> </span>
            <span className="h-[11px] leading-[11px]">Wed</span>
            <span className="h-[11px] leading-[11px]"> </span>
            <span className="h-[11px] leading-[11px]">Fri</span>
            <span className="h-[11px] leading-[11px]"> </span>
          </div>
          {cells.map((col, wi) => (
            <div key={wi} className="flex flex-col gap-[3px]">
              <span className="h-[12px] text-[9.5px] leading-[12px] text-faint">
                {col[0]?.monthLabel ?? ""}
              </span>
              {col.map((c) => (
                <span
                  key={c.key}
                  title={c.future ? "" : `${c.date.toLocaleDateString(locale, { month: "short", day: "numeric" })} · ${t("analytics.commits", { n: c.count })}`}
                  className={`h-[11px] w-[11px] rounded-[2.5px] transition-transform hover:scale-125 ${
                    c.future ? "opacity-0" : ""
                  }`}
                  style={{
                    background: level(c.count),
                    outline: c.key === dateKey(new Date()) ? "1.5px solid var(--accent)" : undefined,
                    outlineOffset: c.key === dateKey(new Date()) ? "1px" : undefined,
                  }}
                />
              ))}
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}

export default function AnalyticsPage() {
  const { t, i18n } = useTranslation();
  const openPost = useApp((s) => s.openPost);
  const toast = useApp((s) => s.toast);
  const [analytics, setAnalytics] = useState<Analytics | null>(null);
  const [posts, setPosts] = useState<PostSummary[]>([]);
  const [schedules, setSchedules] = useState<ScheduledPost[]>([]);
  const [schedBusy, setSchedBusy] = useState<string | null>(null);
  const [err, setErr] = useState<ErrorInfo | null>(null);
  const [metric, setMetric] = useState<Metric>("posts");
  const [month, setMonth] = useState(() => {
    const now = new Date();
    return new Date(now.getFullYear(), now.getMonth(), 1);
  });
  const locale = i18n.language === "en" ? "en-US" : "zh-CN";

  const load = useCallback(async () => {
    try {
      const [an, list, sched] = await Promise.all([
        PostService.Analytics(),
        PostService.List(),
        PostService.Schedules(),
      ]);
      setAnalytics(an);
      setPosts(list ?? []);
      setSchedules(sched ?? []);
      setErr(null);
    } catch (e) {
      setErr(errorInfo(e));
    }
  }, []);

  const scheduleOn = useCallback(
    async (p: PostSummary) => {
      const d = parseDate(p.date);
      if (!d) return;
      setSchedBusy(p.path);
      try {
        const out = await PostService.SchedulePost(p.path, d.getTime());
        setSchedules(out ?? []);
        toast("info", t("analytics.scheduleSet", { title: p.title || p.path, date: p.date.slice(0, 16) }));
      } catch (e) {
        showError(e);
      } finally {
        setSchedBusy(null);
      }
    },
    [toast, t]
  );

  const scheduleOff = useCallback(
    async (p: PostSummary) => {
      setSchedBusy(p.path);
      try {
        const out = await PostService.UnschedulePost(p.path);
        setSchedules(out ?? []);
        toast("info", t("analytics.scheduleRemoved", { title: p.title || p.path }));
      } catch (e) {
        showError(e);
      } finally {
        setSchedBusy(null);
      }
    },
    [toast, t]
  );

  useEffect(() => {
    void load();
  }, [load]);

  const now = new Date();
  const trendDelta = useMemo(() => {
    const m = analytics?.monthly ?? [];
    if (m.length < 2) return 0;
    return m[m.length - 1].posts - m[m.length - 2].posts;
  }, [analytics]);

  const monthEntries = useMemo(() => {
    const map = new Map<string, PostSummary[]>();
    for (const p of posts) {
      const d = parseDate(p.date);
      if (!d) continue;
      if (d.getFullYear() !== month.getFullYear() || d.getMonth() !== month.getMonth()) continue;
      const key = dateKey(d);
      const list = map.get(key) ?? [];
      list.push(p);
      map.set(key, list);
    }
    return map;
  }, [posts, month]);

  const calendarCells = useMemo(() => {
    const first = new Date(month.getFullYear(), month.getMonth(), 1);
    const offset = (first.getDay() + 6) % 7; // Monday first
    const days = new Date(month.getFullYear(), month.getMonth() + 1, 0).getDate();
    const cells: { date: Date | null; key: string }[] = [];
    for (let i = 0; i < offset; i++) cells.push({ date: null, key: `blank-${i}` });
    for (let d = 1; d <= days; d++) {
      const date = new Date(month.getFullYear(), month.getMonth(), d);
      cells.push({ date, key: dateKey(date) });
    }
    while (cells.length % 7 !== 0) cells.push({ date: null, key: `tail-${cells.length}` });
    return cells;
  }, [month]);

  const drafts = useMemo(
    () =>
      posts
        .filter((p) => p.draft)
        .sort((a, b) => b.modTime - a.modTime)
        .slice(0, 6),
    [posts]
  );
  const upcoming = useMemo(
    () =>
      posts
        .filter((p) => {
          const d = parseDate(p.date);
          return !!d && d.getTime() > now.getTime() && !p.page;
        })
        .sort((a, b) => a.date.localeCompare(b.date))
        .slice(0, 8),
    [posts, now]
  );
  const scheduledByPath = useMemo(
    () => new Map(schedules.map((s) => [s.path, s])),
    [schedules]
  );

  const statusClass = (p: PostSummary) => {
    const d = parseDate(p.date);
    if (p.draft) return "bg-accent-soft text-accent";
    if (d && d.getTime() > now.getTime()) return "bg-warn-soft text-warn border border-dashed border-warn/40";
    if (p.published === false) return "bg-warn-soft text-warn";
    if (p.page) return "bg-code text-muted";
    return "bg-ok-soft text-ok";
  };

  const weekdays =
    i18n.language === "en"
      ? ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"]
      : ["一", "二", "三", "四", "五", "六", "日"];

  if (err) {
    return (
      <div className="flex h-full flex-col px-6 pt-1">
        <h1 className="text-[18px] font-semibold">{t("analytics.title")}</h1>
        <div className="mt-4 rounded-xl border border-danger/40 bg-danger-soft p-4 text-[13px]">
          <div className="font-medium text-danger">{err.message}</div>
          <button type="button" className={`${btn} mt-3`} onClick={() => void load()}>
            {t("common.retry")}
          </button>
        </div>
      </div>
    );
  }

  if (!analytics) {
    return (
      <div className="flex h-full items-center justify-center gap-2 text-[13px] text-faint">
        <LoaderCircle size={15} className="animate-spin" />
        {t("analytics.loading")}
      </div>
    );
  }

  const maxTag = Math.max(1, ...(analytics.topTags ?? []).map((x) => x.count));
  const maxCat = Math.max(1, ...(analytics.topCategories ?? []).map((x) => x.count));

  return (
    <div className="flex h-full min-h-0 flex-col">
      <header className="flex items-center gap-3 px-6 pb-3 pt-1">
        <h1 className="text-[18px] font-semibold">{t("analytics.title")}</h1>
        <span className="text-[12px] text-faint">{t("analytics.subtitle")}</span>
        <button
          type="button"
          className={`${iconBtn} ml-auto`}
          title={t("posts.refresh")}
          onClick={() => void load()}
        >
          <RefreshCw size={16} />
        </button>
      </header>
      <div className="min-h-0 flex-1 space-y-4 overflow-auto px-6 pb-8">
        <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
          <KpiCard
            icon={BookOpenText}
            label={t("analytics.kpiPosts")}
            value={String(analytics.totalPosts)}
            hint={t("analytics.kpiPostsHint", {
              pages: analytics.totalPages,
              tags: analytics.totalTags,
            })}
            tone="accent"
          />
          <KpiCard
            icon={ChartColumn}
            label={t("analytics.kpiWords")}
            value={analytics.totalWords.toLocaleString(locale)}
            hint={t("analytics.kpiWordsHint")}
            tone="ok"
          />
          <KpiCard
            icon={Flame}
            label={t("analytics.kpiStreak")}
            value={t("analytics.days", { n: analytics.currentStreak })}
            hint={t("analytics.kpiStreakHint", { n: analytics.activeDays })}
            tone="warn"
          />
          <KpiCard
            icon={FileClock}
            label={t("analytics.kpiDrafts")}
            value={String(analytics.totalDrafts)}
            hint={t("analytics.kpiDraftsHint")}
            tone="muted"
          />
        </div>

        <div className="grid gap-4 xl:grid-cols-[minmax(0,1.65fr)_minmax(0,1fr)]">
          <section className={`${card} p-4`}>
            <div className="mb-2 flex flex-wrap items-center gap-2">
              <h2 className="flex items-center gap-1.5 text-[13px] font-semibold">
                <TrendingUp size={14} className="text-accent" strokeWidth={1.9} />
                {t("analytics.trendTitle")}
              </h2>
              <span
                className={`rounded-full px-2 py-0.5 text-[11px] tabular-nums ${
                  trendDelta >= 0 ? "bg-ok-soft text-ok" : "bg-warn-soft text-warn"
                }`}
              >
                {trendDelta >= 0 ? "+" : ""}
                {trendDelta} {t("analytics.vsLastMonth")}
              </span>
              <div className="ml-auto flex items-center gap-0.5 rounded-lg border border-line bg-paper p-0.5">
                {(["posts", "words"] as Metric[]).map((m) => (
                  <button
                    key={m}
                    type="button"
                    onClick={() => setMetric(m)}
                    className={`rounded-md px-2.5 py-1 text-[11.5px] transition-colors ${
                      metric === m ? "bg-accent-soft font-medium text-accent" : "text-muted hover:text-ink"
                    }`}
                  >
                    {t(m === "posts" ? "analytics.metricPosts" : "analytics.metricWords")}
                  </button>
                ))}
              </div>
            </div>
            <TrendChart data={analytics} metric={metric} />
          </section>

          <section className={`${card} p-4`}>
            <h2 className="mb-3 flex items-center gap-1.5 text-[13px] font-semibold">
              <ChartColumn size={14} className="text-accent" strokeWidth={1.9} />
              {t("analytics.topTaxonomy")}
            </h2>
            <div className="space-y-4">
              <div>
                <div className="mb-1.5 text-[11px] font-medium uppercase tracking-wider text-faint">
                  {t("taxonomy.tags")}
                </div>
                {(analytics.topTags ?? []).length === 0 ? (
                  <div className="text-[12px] text-faint">{t("analytics.noData")}</div>
                ) : (
                  <div className="space-y-1.5">
                    {(analytics.topTags ?? []).map((x) => (
                      <div key={x.name} className="flex items-center gap-2 text-[12px]">
                        <span className="w-[88px] shrink-0 truncate text-muted" title={x.name}>
                          {x.name}
                        </span>
                        <div className="h-1.5 min-w-0 flex-1 overflow-hidden rounded-full bg-code">
                          <div
                            className="h-full rounded-full bg-accent/75"
                            style={{ width: `${Math.max(6, (x.count / maxTag) * 100)}%` }}
                          />
                        </div>
                        <span className="w-6 shrink-0 text-right text-[11px] tabular-nums text-faint">
                          {x.count}
                        </span>
                      </div>
                    ))}
                  </div>
                )}
              </div>
              <div>
                <div className="mb-1.5 text-[11px] font-medium uppercase tracking-wider text-faint">
                  {t("taxonomy.categories")}
                </div>
                {(analytics.topCategories ?? []).length === 0 ? (
                  <div className="text-[12px] text-faint">{t("analytics.noData")}</div>
                ) : (
                  <div className="space-y-1.5">
                    {(analytics.topCategories ?? []).map((x) => (
                      <div key={x.name} className="flex items-center gap-2 text-[12px]">
                        <span className="w-[88px] shrink-0 truncate text-muted" title={x.name}>
                          {x.name}
                        </span>
                        <div className="h-1.5 min-w-0 flex-1 overflow-hidden rounded-full bg-code">
                          <div
                            className="h-full rounded-full bg-ok/70"
                            style={{ width: `${Math.max(6, (x.count / maxCat) * 100)}%` }}
                          />
                        </div>
                        <span className="w-6 shrink-0 text-right text-[11px] tabular-nums text-faint">
                          {x.count}
                        </span>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            </div>
          </section>
        </div>

        <section className={`${card} p-4`}>
          <h2 className="mb-2 flex items-center gap-1.5 text-[13px] font-semibold">
            <Flame size={14} className="text-accent" strokeWidth={1.9} />
            {t("analytics.heatmapTitle")}
          </h2>
          <Heatmap data={analytics} />
        </section>

        <div className="grid gap-4 xl:grid-cols-[minmax(0,1.65fr)_minmax(0,1fr)]">
          <section className={`${card} overflow-hidden`}>
            <div className="flex items-center gap-2 border-b border-line px-4 py-2.5">
              <CalendarDays size={14} className="text-accent" strokeWidth={1.9} />
              <h2 className="text-[13px] font-semibold">{t("analytics.calendarTitle")}</h2>
              <div className="ml-auto flex items-center gap-0.5">
                <button
                  type="button"
                  className={iconBtn}
                  onClick={() => setMonth(new Date(month.getFullYear(), month.getMonth() - 1, 1))}
                  aria-label={t("analytics.prevMonth")}
                >
                  <ChevronLeft size={15} />
                </button>
                <span className="min-w-[96px] text-center text-[12px] font-medium">
                  {month.toLocaleDateString(locale, { year: "numeric", month: "long" })}
                </span>
                <button
                  type="button"
                  className={iconBtn}
                  onClick={() => setMonth(new Date(month.getFullYear(), month.getMonth() + 1, 1))}
                  aria-label={t("analytics.nextMonth")}
                >
                  <ChevronRight size={15} />
                </button>
                <button
                  type="button"
                  className={`${btn} ml-1 px-2 py-1 text-[11.5px]`}
                  onClick={() => {
                    const n = new Date();
                    setMonth(new Date(n.getFullYear(), n.getMonth(), 1));
                  }}
                >
                  {t("analytics.today")}
                </button>
              </div>
            </div>
            <div className="grid grid-cols-7 border-b border-line bg-raised/60 text-center text-[10.5px] text-faint">
              {weekdays.map((w) => (
                <div key={w} className="py-1.5">
                  {w}
                </div>
              ))}
            </div>
            <div className="grid grid-cols-7">
              {calendarCells.map(({ date, key }) => {
                const entries = date ? monthEntries.get(key) ?? [] : [];
                const isToday = !!date && dateKey(date) === dateKey(now);
                return (
                  <div
                    key={key}
                    className={`min-h-[82px] border-b border-r border-line p-1.5 [&:nth-child(7n)]:border-r-0 ${
                      date ? "" : "bg-raised/30"
                    }`}
                  >
                    {date && (
                      <div
                        className={`mb-1 inline-flex h-5 w-5 items-center justify-center rounded-full text-[11px] tabular-nums ${
                          isToday ? "bg-accent font-medium text-on-accent" : "text-faint"
                        }`}
                      >
                        {date.getDate()}
                      </div>
                    )}
                    <div className="space-y-1">
                      {entries.slice(0, 2).map((p) => (
                        <button
                          key={p.path}
                          type="button"
                          title={`${p.title || p.path} · ${t("analytics.wordsCount", { n: p.words })}`}
                          onClick={() => openPost(p.path)}
                          className={`block w-full truncate rounded px-1.5 py-0.5 text-left text-[10.5px] font-medium transition-opacity hover:opacity-80 ${statusClass(p)}`}
                        >
                          {p.title || p.path}
                        </button>
                      ))}
                      {entries.length > 2 && (
                        <div className="px-1 text-[10px] text-faint">+{entries.length - 2}</div>
                      )}
                    </div>
                  </div>
                );
              })}
            </div>
          </section>

          <div className="space-y-4">
            <section className={`${card} p-4`}>
              <h2 className="mb-2 flex items-center gap-1.5 text-[13px] font-semibold">
                <FileClock size={14} className="text-accent" strokeWidth={1.9} />
                {t("analytics.draftsTitle")}
              </h2>
              {drafts.length === 0 ? (
                <div className="text-[12px] text-faint">{t("analytics.noDrafts")}</div>
              ) : (
                <div className="space-y-1.5">
                  {drafts.map((p) => {
                    const days = Math.max(0, Math.floor((Date.now() - p.modTime) / 86400000));
                    return (
                      <button
                        key={p.path}
                        type="button"
                        onClick={() => openPost(p.path)}
                        className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-[12px] transition-colors hover:bg-hover"
                      >
                        <span className="min-w-0 flex-1 truncate">{p.title || p.path}</span>
                        <span className="shrink-0 rounded-full bg-accent-soft px-1.5 py-0.5 text-[10px] text-accent">
                          {t("analytics.ageDays", { n: days })}
                        </span>
                      </button>
                    );
                  })}
                </div>
              )}
            </section>

            <section className={`${card} p-4`}>
              <h2 className="mb-2 flex items-center gap-1.5 text-[13px] font-semibold">
                <CalendarDays size={14} className="text-accent" strokeWidth={1.9} />
                {t("analytics.upcomingTitle")}
              </h2>
              {upcoming.length === 0 ? (
                <div className="text-[12px] text-faint">{t("analytics.noUpcoming")}</div>
              ) : (
                <div className="space-y-1.5">
                  {upcoming.map((p) => {
                    const sched = scheduledByPath.get(p.path);
                    const schedulable = p.draft || p.published === false;
                    const badgeCls = p.draft
                      ? "bg-accent-soft text-accent"
                      : p.published === false
                        ? "bg-warn-soft text-warn"
                        : "bg-ok-soft text-ok";
                    const badgeKey = p.draft
                      ? "posts.status.draft"
                      : p.published === false
                        ? "posts.status.unpublished"
                        : "posts.status.published";
                    return (
                      <div
                        key={p.path}
                        className="flex items-center gap-1.5 rounded-lg px-2 py-1.5 text-[12px] transition-colors hover:bg-hover"
                      >
                        <button
                          type="button"
                          onClick={() => openPost(p.path)}
                          className="flex min-w-0 flex-1 items-center gap-2 text-left"
                        >
                          <span className="min-w-0 flex-1 truncate">{p.title || p.path}</span>
                          <span className={`shrink-0 rounded-full px-1.5 py-0.5 text-[10px] ${badgeCls}`}>
                            {t(badgeKey)}
                          </span>
                          <span className="shrink-0 font-mono text-[10.5px] text-warn">
                            {p.date.slice(0, 16)}
                          </span>
                        </button>
                        {schedulable &&
                          (sched ? (
                            <button
                              type="button"
                              disabled={schedBusy === p.path}
                              title={t("analytics.scheduleOffHint")}
                              onClick={() => void scheduleOff(p)}
                              className="inline-flex shrink-0 items-center gap-1 rounded-full bg-accent-soft px-2 py-0.5 text-[10.5px] font-medium text-accent transition-colors hover:bg-accent/15 disabled:opacity-50"
                            >
                              {schedBusy === p.path ? (
                                <LoaderCircle size={11} className="animate-spin" />
                              ) : (
                                <CalendarClock size={11} />
                              )}
                              {t("analytics.scheduledBadge")}
                            </button>
                          ) : (
                            <button
                              type="button"
                              disabled={schedBusy === p.path}
                              title={t("analytics.scheduleOnHint")}
                              onClick={() => void scheduleOn(p)}
                              className="inline-flex shrink-0 items-center gap-1 rounded-full border border-line bg-raised px-2 py-0.5 text-[10.5px] text-muted transition-colors hover:text-accent disabled:opacity-50"
                            >
                              {schedBusy === p.path ? (
                                <LoaderCircle size={11} className="animate-spin" />
                              ) : (
                                <CalendarClock size={11} />
                              )}
                              {t("analytics.scheduleOn")}
                            </button>
                          ))}
                      </div>
                    );
                  })}
                </div>
              )}
            </section>
          </div>
        </div>
      </div>
    </div>
  );
}
