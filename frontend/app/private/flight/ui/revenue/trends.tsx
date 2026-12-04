"use client";

// Trends and comparison: tabel metrik (Day / Week / 30 days / Month vs
// periode sebelumnya yang setara) + chart maks 3 metrik / 2 satuan.

import { Check, Plus, X } from "lucide-react";
import { useEffect, useMemo, useRef, useState } from "react";
import {
  Bar,
  CartesianGrid,
  Cell,
  ComposedChart,
  ReferenceLine,
  Line,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { RevenueMetric } from "../../models/revenue";
import {
  addDays,
  dateToYmd,
  dayName,
  emptyMetric,
  fmtDayMonth,
  fmtKg,
  fmtNum,
  fmtRange,
  fmtRp,
  isLoss,
  mondayOf,
  sumMetrics,
  ymdToDate,
} from "./lib";
import { MetricDef, metricOf, MONEY_UNITS, TICKET_METRICS } from "./metrics";
import { AssetLayoutScrolly } from "@/assets/layout";
import { GRADIENT, GRADIENT_CSS, SERIES } from "@/lib/kpi";
import {
  ChartGradients,
  ChartTooltip,
  Delta,
  SeriesStyle,
  Swatch,
} from "./parts";
import { AssetPanel, AssetSegment } from "@/assets/panel";

type View = "day" | "week" | "days30" | "month";
type Pick = { key: string };
type Look = { style: SeriesStyle; bar: boolean };

const DEFAULT = ["rph", "cph", "lf"];
const LAST: Record<View, string> = {
  day: "",
  week: "Last week",
  days30: "Previous 30 days",
  month: "Last month",
};

// Gaya tiap metrik terpilih, mengikuti chart lama:
// metrik hasil = batang gradasi (merah kalau di bawah cost / rugi),
// pembanding (cost) = garis merah putus-putus, lainnya = garis gradasi LF.
function looks(picks: Pick[]): Map<string, Look> {
  const defs = picks.map((p) => ({ key: p.key, def: metricOf(p.key) }));
  const bar =
    defs
      .filter((d) => !d.def.reference && d.def.unit !== "percent")
      .sort((a, b) => Number(!!b.def.lossRule) - Number(!!a.def.lossRule))[0]
      ?.key ?? null;
  const out = new Map<string, Look>();
  const used = new Set<SeriesStyle>();
  if (bar) {
    out.set(bar, { style: "high", bar: true });
    used.add("high");
  }
  for (const d of defs) {
    if (d.key === bar) continue;
    const order: SeriesStyle[] = d.def.reference
      ? ["cost", "lf", "high"]
      : ["lf", "high", "cost"];
    const style = order.find((s) => !used.has(s)) ?? "lf";
    used.add(style);
    out.set(d.key, { style, bar: false });
  }
  return out;
}

export default function Trends({
  history,
  date,
  historyFrom,
  metrics = TICKET_METRICS,
  defaults = DEFAULT,
}: {
  history: RevenueMetric[];
  date: number;
  historyFrom: number;
  // Key metrik yang tersedia (urutan baris tabel) & pilihan awal chart
  metrics?: string[];
  defaults?: string[];
}) {
  const list = metrics.map(metricOf);
  const byDate = useMemo(
    () => new Map(history.map((h) => [Number(h.key), h])),
    [history],
  );
  const D = ymdToDate(date);
  const sumRange = (a: Date, b: Date) => {
    const rows: RevenueMetric[] = [];
    for (let d = a; d <= b; d = addDays(d, 1)) {
      const r = byDate.get(dateToYmd(d));
      if (r) rows.push(r);
    }
    return rows.length ? sumMetrics(rows) : null;
  };

  // Periode sekarang vs sebelumnya
  const firstHist = ymdToDate(historyFrom);
  const monthStart = new Date(Date.UTC(D.getUTCFullYear(), D.getUTCMonth(), 1));
  const prevMonthStart = new Date(
    Date.UTC(D.getUTCFullYear(), D.getUTCMonth() - 1, 1),
  );
  const prevMonthLast = addDays(monthStart, -1);
  const isMonthEnd = addDays(D, 1).getUTCMonth() !== D.getUTCMonth();
  const prevMonthEnd =
    isMonthEnd || D.getUTCDate() > prevMonthLast.getUTCDate()
      ? prevMonthLast
      : new Date(
          Date.UTC(
            prevMonthStart.getUTCFullYear(),
            prevMonthStart.getUTCMonth(),
            D.getUTCDate(),
          ),
        );
  const periods: Record<
    View,
    { now: [Date, Date]; prev: [Date, Date]; title: string }
  > = {
    day: { now: [D, D], prev: [addDays(D, -7), addDays(D, -7)], title: "Day" },
    week: {
      now: [mondayOf(D), D],
      prev: [addDays(mondayOf(D), -7), addDays(D, -7)],
      title: "Week",
    },
    // 30 hari terakhir s.d. tanggal dipilih, lintas bulan
    days30: {
      now: [addDays(D, -29), D],
      prev: [addDays(D, -59), addDays(D, -30)],
      title: "30 days",
    },
    month: {
      now: [monthStart, D],
      prev: [prevMonthStart, prevMonthEnd],
      title: "Month",
    },
  };
  const sums = Object.fromEntries(
    (Object.keys(periods) as View[]).map((v) => {
      const p = periods[v];
      const prevOk = p.prev[0] >= firstHist;
      return [
        v,
        {
          now: sumRange(...p.now) ?? emptyMetric(),
          prev: prevOk ? sumRange(...p.prev) : null,
        },
      ];
    }),
  ) as Record<View, { now: RevenueMetric; prev: RevenueMetric | null }>;

  // Pilihan metrik
  const [picks, setPicks] = useState<Pick[]>(() =>
    defaults.map((key) => ({ key })),
  );
  const [reason, setReason] = useState<{ key: string; text: string } | null>(
    null,
  );
  const [view, setView] = useState<View>("day");
  const [lastOverride, setLastOverride] = useState<boolean | null>(null);
  const [asTable, setAsTable] = useState(false);
  const showLast = lastOverride ?? picks.length === 1;

  const toggle = (m: MetricDef) => {
    setReason(null);
    if (picks.some((p) => p.key === m.key)) {
      if (picks.length === 1) return; // minimal satu
      setPicks(picks.filter((p) => p.key !== m.key));
      setLastOverride(null);
      return;
    }
    // Rupiah jenis lain dilepas otomatis
    const next = MONEY_UNITS.includes(m.unit)
      ? picks.filter((p) => {
          const u = metricOf(p.key).unit;
          return !MONEY_UNITS.includes(u) || u === m.unit;
        })
      : [...picks];
    if (next.length >= 3)
      return setReason({ key: m.key, text: "Up to 3 metrics" });
    const units = new Set([...next.map((p) => metricOf(p.key).unit), m.unit]);
    if (units.size > 2)
      return setReason({
        key: m.key,
        text: "Up to 2 units: left and right axis",
      });
    setPicks([...next, { key: m.key }]);
    setLastOverride(null);
  };
  const look = looks(picks);
  const belowCost = picks.some(
    (p) => look.get(p.key)!.bar && metricOf(p.key).lossRule,
  );

  return (
    <AssetPanel
      title="Trends and comparison"
      note="Day = same weekday last week. Week and month = up to the same day of the previous period. 30 days = the 30 days before that. Click a row to add or remove that metric in the chart (up to 3)."
    >
      {/* Di bawah 2xl: chart dulu (tujuan), tabel jadi rincian di bawahnya.
          Di 2xl: tabel kiri, chart kanan. */}
      <div className="grid grid-cols-1 gap-3 2xl:grid-cols-2">
        {/* Tabel metrik (gaya tabel chart lama). Di bawah md hanya kolom
            periode yang aktif, supaya tidak perlu geser ke samping. */}
        <AssetLayoutScrolly className="h-full w-full min-w-0 p-3">
          <table className="w-full text-sm">
            <thead>
              <tr className="h-10 text-left text-[0.6875rem] text-slate-500">
                <th className="sticky top-0 z-10 bg-slate-100 px-3 font-semibold shadow-[inset_0_-1px_0_var(--color-slate-300)]">
                  Metric
                </th>
                {(Object.keys(periods) as View[]).map((v) => {
                  const p = periods[v];
                  return (
                    <th
                      key={v}
                      className={`sticky top-0 z-10 bg-slate-100 px-3 py-1 text-right font-semibold shadow-[inset_0_-1px_0_var(--color-slate-300)] ${v === view ? "" : "hidden md:table-cell"}`}
                      aria-sort="none"
                    >
                      <button
                        type="button"
                        onClick={() => setView(v)}
                        aria-pressed={view === v}
                        className={`rounded px-1 text-right ${view === v ? "bg-sky-100 text-sky-900" : "hover:bg-white"}`}
                        title="Show this period in the chart"
                      >
                        {p.title}
                        <span className="block font-normal text-slate-400">
                          {fmtRange(...p.now)} vs {fmtRange(...p.prev)}
                        </span>
                      </button>
                    </th>
                  );
                })}
              </tr>
            </thead>
            <tbody>
              {list.map((m) => {
                const pick = picks.find((p) => p.key === m.key);
                // Seluruh baris bisa diklik. Tombol di sel pertama tetap ada
                // untuk keyboard: klik/Enter-nya naik ke onClick baris.
                return (
                  <tr
                    key={m.key}
                    onClick={() => toggle(m)}
                    title={
                      reason?.key === m.key
                        ? reason.text
                        : pick
                          ? "Remove from chart"
                          : "Add to chart"
                    }
                    className={`group cursor-pointer border-b border-slate-200 duration-200 ${
                      pick ? "bg-white" : "hover:bg-white/60"
                    }`}
                  >
                    <td
                      className={`px-3 py-1.5 ${pick ? "shadow-[inset_3px_0_0_var(--color-sky-700)]" : ""}`}
                    >
                      <button
                        type="button"
                        aria-pressed={!!pick}
                        className={`flex items-center gap-2 text-left text-xs focus-visible:outline-none ${
                          pick
                            ? "font-semibold text-sky-900"
                            : "font-medium text-slate-600 group-hover:text-sky-800"
                        }`}
                      >
                        <span
                          className={`flex h-5 w-5 shrink-0 items-center justify-center rounded-md ring-1 group-focus-within:ring-2 group-focus-within:ring-sky-500 ${
                            pick
                              ? "bg-sky-800 text-white ring-sky-800"
                              : "bg-white text-slate-400 ring-slate-300 group-hover:text-sky-800"
                          }`}
                        >
                          {pick ? (
                            <Check className="h-3.5 w-3.5" />
                          ) : (
                            <Plus className="h-3.5 w-3.5" />
                          )}
                        </span>
                        {pick && (
                          <Swatch
                            style={look.get(m.key)!.style}
                            bar={look.get(m.key)?.bar}
                          />
                        )}
                        {m.label}
                      </button>
                      {reason?.key === m.key && (
                        <span className="block text-[0.6875rem] text-[#d03b3b]">
                          {reason.text}
                        </span>
                      )}
                    </td>
                    {(Object.keys(periods) as View[]).map((v) => {
                      const s = sums[v];
                      const now = m.value(s.now);
                      const prev = s.prev ? m.value(s.prev) : null;
                      return (
                        <td
                          key={v}
                          className={`px-3 py-1.5 text-right align-top ${v === view ? "bg-sky-50/70" : "hidden md:table-cell"}`}
                        >
                          <div className="font-semibold text-slate-800 tabular-nums">
                            {m.format(now)}
                          </div>
                          {s.prev ? (
                            <Delta
                              now={now}
                              before={prev}
                              kind={m.delta}
                              good={m.good}
                            />
                          ) : (
                            <span className="text-[0.6875rem] text-slate-400">
                              No data to compare yet
                            </span>
                          )}
                        </td>
                      );
                    })}
                  </tr>
                );
              })}
            </tbody>
          </table>
        </AssetLayoutScrolly>

        {/* Chart (langsung di container, seperti chart lama). Di 2xl chart
            mengisi tinggi baris = tinggi tabel metrik, tanpa ruang kosong */}
        <div className="order-first flex min-w-0 flex-col gap-2 2xl:order-0">
          <div className="flex flex-wrap items-center gap-2">
            <AssetSegment
              label="Chart period"
              value={view}
              options={(Object.keys(periods) as View[]).map((v) => [
                v,
                periods[v].title,
              ])}
              onChange={(v) => setView(v as View)}
            />
            {view !== "day" && (
              <label className="flex items-center gap-1 text-xs text-slate-600">
                <input
                  type="checkbox"
                  checked={showLast}
                  onChange={(e) => setLastOverride(e.target.checked)}
                />
                {LAST[view]}
              </label>
            )}
            <button
              type="button"
              onClick={() => setAsTable((t) => !t)}
              className="ml-auto cursor-pointer rounded-lg bg-white px-2.5 py-1 text-xs font-semibold text-sky-800 ring-1 ring-slate-200 duration-200 hover:bg-slate-50"
            >
              {asTable ? "Show chart" : "Show as table"}
            </button>
          </div>
          {/* Metrik terpilih = chip legenda yang bisa dilepas (x) */}
          <div className="relative flex flex-wrap items-center gap-2 text-xs text-slate-600">
            <span className="font-semibold text-slate-500">
              In chart ({picks.length}/3):
            </span>
            {picks.map((p) => {
              const l = look.get(p.key)!;
              const def = metricOf(p.key);
              const only = picks.length === 1;
              return (
                <span
                  key={p.key}
                  className="inline-flex items-center gap-1.5 rounded-lg bg-white py-1 pr-1 pl-2 font-semibold text-sky-900 ring-1 ring-sky-300"
                >
                  <Swatch style={l.style} bar={l.bar} />
                  {def.label}
                  <button
                    type="button"
                    disabled={only}
                    onClick={() => toggle(def)}
                    aria-label={`Remove ${def.label} from chart`}
                    title={only ? "At least one metric stays" : "Remove"}
                    className="cursor-pointer rounded p-0.5 text-slate-400 hover:bg-slate-100 hover:text-slate-700 disabled:cursor-default disabled:opacity-30"
                  >
                    <X className="h-3 w-3" />
                  </button>
                </span>
              );
            })}
            {/* Di bawah 2xl tabel ada di bawah chart: pilih metrik dari sini */}
            <MetricPicker
              metrics={list}
              picks={picks}
              reason={reason}
              onToggle={toggle}
              look={look}
            />
          </div>
          {/* Keterangan tambahan, hanya kalau ada isinya */}
          {!asTable && (belowCost || (showLast && view !== "day")) && (
            <div className="flex flex-wrap gap-x-3 gap-y-1 text-xs text-slate-600">
              {belowCost && (
                <span className="inline-flex items-center gap-1.5">
                  <span
                    className="h-2.5 w-2.5 shrink-0 rounded-sm"
                    style={{ background: GRADIENT_CSS.low }}
                  />
                  Below cost
                </span>
              )}
              {showLast && view !== "day" && (
                <span className="text-slate-400">
                  Faded dashed = {LAST[view].toLowerCase()}
                </span>
              )}
            </div>
          )}
          <TrendChart
            byDate={byDate}
            D={D}
            view={view}
            picks={picks}
            look={look}
            showLast={showLast && view !== "day"}
            asTable={asTable}
          />
        </div>
      </div>
    </AssetPanel>
  );
}

// Daftar centang metrik di dekat chart (hanya di bawah 2xl). Aturan sama
// dengan klik baris tabel: maks 3 metrik, maks 2 satuan, alasan ditampilkan.
function MetricPicker({
  metrics,
  picks,
  reason,
  onToggle,
  look,
}: {
  metrics: MetricDef[];
  picks: Pick[];
  reason: { key: string; text: string } | null;
  onToggle: (m: MetricDef) => void;
  look: Map<string, Look>;
}) {
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!open) return;
    const close = (e: MouseEvent) => {
      if (!ref.current?.contains(e.target as Node)) setOpen(false);
    };
    const esc = (e: KeyboardEvent) => e.key === "Escape" && setOpen(false);
    document.addEventListener("mousedown", close);
    document.addEventListener("keydown", esc);
    return () => {
      document.removeEventListener("mousedown", close);
      document.removeEventListener("keydown", esc);
    };
  }, [open]);
  return (
    // Popover diposisikan terhadap baris chip (bukan tombol), jadi tidak
    // keluar layar walau tombol terlipat ke kanan.
    <div className="2xl:hidden" ref={ref}>
      <button
        type="button"
        aria-expanded={open}
        onClick={() => setOpen((o) => !o)}
        className="inline-flex cursor-pointer items-center gap-1 rounded-lg bg-sky-800 py-1 pr-2.5 pl-2 font-semibold text-white duration-200 hover:bg-sky-700"
      >
        <Plus className="h-3.5 w-3.5" />
        Add metric
      </button>
      {open && (
        <div className="absolute top-full left-0 z-30 mt-1 w-full max-w-sm rounded-xl bg-white p-1.5 shadow-lg ring-1 ring-slate-200">
          <ul className="max-h-80 overflow-auto">
            {metrics.map((m) => {
              const pick = picks.find((p) => p.key === m.key);
              return (
                <li key={m.key}>
                  <button
                    type="button"
                    aria-pressed={!!pick}
                    onClick={() => onToggle(m)}
                    className={`flex w-full cursor-pointer items-center gap-2 rounded-lg px-2 py-2 text-left text-xs duration-200 ${
                      pick
                        ? "bg-sky-50 font-semibold text-sky-900"
                        : "font-medium text-slate-600 hover:bg-slate-50"
                    }`}
                  >
                    <span
                      className={`flex h-5 w-5 shrink-0 items-center justify-center rounded-md ring-1 ${
                        pick
                          ? "bg-sky-800 text-white ring-sky-800"
                          : "bg-white text-slate-400 ring-slate-300"
                      }`}
                    >
                      {pick ? (
                        <Check className="h-3.5 w-3.5" />
                      ) : (
                        <Plus className="h-3.5 w-3.5" />
                      )}
                    </span>
                    {pick && (
                      <Swatch
                        style={look.get(m.key)!.style}
                        bar={look.get(m.key)?.bar}
                      />
                    )}
                    <span className="flex-1">
                      {m.label}
                      {reason?.key === m.key && (
                        <span className="block font-normal text-[#d03b3b]">
                          {reason.text}
                        </span>
                      )}
                    </span>
                  </button>
                </li>
              );
            })}
          </ul>
        </div>
      )}
    </div>
  );
}

type Point = { label: string; loss?: boolean } & Record<
  string,
  number | null | string | boolean | undefined
>;

function TrendChart({
  byDate,
  D,
  view,
  picks,
  look,
  showLast,
  asTable,
}: {
  byDate: Map<number, RevenueMetric>;
  D: Date;
  view: View;
  picks: Pick[];
  look: Map<string, Look>;
  showLast: boolean;
  asTable: boolean;
}) {
  const defs = picks.map((p) => ({
    ...p,
    def: metricOf(p.key),
    ...look.get(p.key)!,
  }));
  const units = [...new Set(defs.map((d) => d.def.unit))];
  const axisOf = (u: string) =>
    units.indexOf(u as never) === 0 ? "left" : "right";

  const value = (d: Date | null, def: MetricDef) => {
    if (!d) return null;
    const m = byDate.get(dateToYmd(d));
    return m ? def.value(m) : null;
  };
  const lossAt = (d: Date | null) => {
    if (!d) return false;
    const m = byDate.get(dateToYmd(d));
    return m ? isLoss(m) : false;
  };

  // Titik chart per tampilan
  const points: Point[] = [];
  if (view === "day") {
    for (let i = 8; i >= 0; i--) {
      const d = addDays(D, -7 * i);
      const p: Point = {
        label: `${dayName(d)} ${fmtDayMonth(d)}`,
        loss: lossAt(d),
      };
      defs.forEach((x) => (p[x.key] = value(d, x.def)));
      points.push(p);
    }
  } else if (view === "week") {
    const mon = mondayOf(D);
    for (let i = 0; i < 7; i++) {
      const d = addDays(mon, i);
      const cur = d <= D ? d : null;
      const p: Point = { label: dayName(d), loss: lossAt(cur) };
      defs.forEach((x) => {
        p[x.key] = value(cur, x.def);
        p[`${x.key}_prev`] = value(addDays(d, -7), x.def);
      });
      points.push(p);
    }
  } else if (view === "days30") {
    // Satu titik per hari, 30 hari s.d. tanggal dipilih (lintas bulan)
    for (let i = 29; i >= 0; i--) {
      const d = addDays(D, -i);
      const p: Point = { label: fmtDayMonth(d), loss: lossAt(d) };
      defs.forEach((x) => {
        p[x.key] = value(d, x.def);
        p[`${x.key}_prev`] = value(addDays(d, -30), x.def);
      });
      points.push(p);
    }
  } else {
    const prevStart = new Date(
      Date.UTC(D.getUTCFullYear(), D.getUTCMonth() - 1, 1),
    );
    for (let day = 1; day <= 31; day++) {
      const d = new Date(Date.UTC(D.getUTCFullYear(), D.getUTCMonth(), day));
      const cur = d.getUTCMonth() === D.getUTCMonth() && d <= D ? d : null;
      const pd = new Date(
        Date.UTC(prevStart.getUTCFullYear(), prevStart.getUTCMonth(), day),
      );
      const prev = pd.getUTCMonth() === prevStart.getUTCMonth() ? pd : null;
      const p: Point = { label: String(day), loss: lossAt(cur) };
      defs.forEach((x) => {
        p[x.key] = value(cur, x.def);
        p[`${x.key}_prev`] = value(prev, x.def);
      });
      points.push(p);
    }
  }

  const tick = (u: string) => (v: number) =>
    MONEY_UNITS.includes(u as never)
      ? fmtRp(v)
      : u === "percent"
        ? `${Math.round(v * 100)}%`
        : u === "kg" || u === "kg_flight"
          ? fmtKg(v)
          : fmtNum(v);

  if (asTable) {
    return (
      <div className="max-h-80 overflow-auto 2xl:h-0 2xl:max-h-none 2xl:min-h-72 2xl:flex-1">
        <table className="w-full text-xs">
          <thead>
            <tr className="text-left text-slate-500">
              <th className="sticky top-0 z-10 bg-slate-100 px-2 py-1 shadow-[inset_0_-1px_0_var(--color-slate-300)]">
                Period
              </th>
              {defs.map((x) => (
                <th
                  key={x.key}
                  className="sticky top-0 z-10 bg-slate-100 px-2 py-1 text-right shadow-[inset_0_-1px_0_var(--color-slate-300)]"
                >
                  {x.def.label}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {points.map((p) => (
              <tr key={p.label} className="border-t border-slate-100">
                <td className="px-2 py-1">{p.label}</td>
                {defs.map((x) => (
                  <td key={x.key} className="px-2 py-1 text-right tabular-nums">
                    {x.def.format(p[x.key] as number | null)}
                    {showLast && (
                      <span className="block text-slate-400">
                        prev {x.def.format(p[`${x.key}_prev`] as number | null)}
                      </span>
                    )}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    );
  }

  // Gaya garis per peran (chart lama)
  const stroke = (s: SeriesStyle) =>
    s === "lf"
      ? "url(#trendLf)"
      : s === "cost"
        ? GRADIENT.cost
        : GRADIENT.highStart;
  const width = (s: SeriesStyle) => (s === "lf" ? 4 : 2);

  return (
    <div className="h-72 w-full 2xl:h-0 2xl:min-h-72 2xl:flex-1">
      <ResponsiveContainer width="100%" height="100%">
        <ComposedChart
          data={points}
          margin={{ top: 8, right: 0, bottom: 0, left: 0 }}
          barCategoryGap="20%"
        >
          <ChartGradients id="trend" />
          <CartesianGrid stroke={SERIES.grid} vertical={false} />
          <XAxis
            dataKey="label"
            tickLine={false}
            axisLine={false}
            tick={{ fill: SERIES.axis, fontSize: 10 }}
            minTickGap={8}
          />
          {units.map((u, i) => (
            <YAxis
              key={u}
              yAxisId={i === 0 ? "left" : "right"}
              orientation={i === 0 ? "left" : "right"}
              width={56}
              tickLine={false}
              axisLine={false}
              tick={{ fill: SERIES.axis, fontSize: 10 }}
              tickFormatter={tick(u)}
              domain={u === "percent" ? ["auto", "auto"] : undefined}
            />
          ))}
          <Tooltip
            cursor={{ fill: "rgba(11,11,11,0.05)" }}
            content={(props) => (
              <ChartTooltip
                {...props}
                row={(v, name) => {
                  const def = metricOf(name.replace(/_prev$/, ""));
                  return [
                    `${def.label}${name.endsWith("_prev") ? " (previous)" : ""}`,
                    def.format(v),
                  ];
                }}
              />
            )}
          />
          <ReferenceLine yAxisId="left" y={0} stroke={SERIES.muted} />
          {showLast &&
            defs.map((x) => (
              <Line
                key={`${x.key}_prev`}
                yAxisId={axisOf(x.def.unit)}
                dataKey={`${x.key}_prev`}
                stroke={x.bar ? GRADIENT.highStart : stroke(x.style)}
                strokeOpacity={0.35}
                strokeDasharray="5 4"
                strokeWidth={2}
                dot={false}
                isAnimationActive={false}
                connectNulls
              />
            ))}
          {defs.map((x) =>
            x.bar ? (
              <Bar
                key={x.key}
                yAxisId={axisOf(x.def.unit)}
                dataKey={x.key}
                radius={[4, 4, 0, 0]}
                isAnimationActive={false}
              >
                {points.map((p, i) => (
                  <Cell
                    key={i}
                    fill={
                      (x.def.lossRule && p.loss) || Number(p[x.key]) < 0
                        ? "url(#trendLow)"
                        : "url(#trendHigh)"
                    }
                  />
                ))}
              </Bar>
            ) : (
              <Line
                key={x.key}
                yAxisId={axisOf(x.def.unit)}
                type="monotone"
                dataKey={x.key}
                stroke={stroke(x.style)}
                strokeWidth={width(x.style)}
                strokeDasharray={x.style === "cost" ? "5 3" : undefined}
                activeDot={{ r: 5 }}
                dot={(props: { cx?: number; cy?: number; index?: number }) => {
                  const p = points[props.index ?? 0];
                  if (
                    x.style === "cost" ||
                    props.cx === undefined ||
                    props.cy === undefined ||
                    p?.[x.key] === null
                  )
                    return <g key={props.index} />;
                  const red =
                    (x.def.lossRule && p?.loss) || Number(p?.[x.key]) < 0;
                  return (
                    <circle
                      key={props.index}
                      cx={props.cx}
                      cy={props.cy}
                      r={red ? 4 : 3}
                      fill={red ? GRADIENT.lowStart : "white"}
                      stroke={red ? "white" : stroke(x.style)}
                      strokeWidth={red ? 1.5 : x.style === "lf" ? 3 : 2}
                    />
                  );
                }}
                isAnimationActive={false}
                connectNulls={false}
              />
            ),
          )}
        </ComposedChart>
      </ResponsiveContainer>
    </div>
  );
}
