"use client";

// Prime time: pola per jam berangkat & per hari x slot selama 30 hari.
// Metrik jumlah dirata-rata per hari (heatmap: per kemunculan hari itu),
// rasio dipakai apa adanya.

import { useMemo, useState } from "react";
import {
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { RevenueMetric } from "../../models/revenue";
import {
  emptyMetric,
  fmtDate,
  isLoss,
  perDay,
  sumMetrics,
  WEEKDAYS,
  ymdToDate,
} from "./lib";
import { MetricDef, metricOf, MONEY_UNITS } from "./metrics";
import { AssetLayoutScrolly } from "@/assets/layout";
import { GRADIENT, SERIES } from "@/lib/kpi";
import { ChartGradients, ChartTooltip } from "./parts";
import { AssetPanel, AssetSegment } from "@/assets/panel";

const PRIME_METRICS = ["pax", "flights", "lf", "revenue", "rph", "pph"];
const BUCKETS: { key: string; label: string; from: number; to: number }[] = [
  { key: "Dawn", label: "dawn 00–04", from: 0, to: 4 },
  { key: "Morning", label: "morning 05–10", from: 5, to: 10 },
  { key: "Afternoon", label: "afternoon 11–14", from: 11, to: 14 },
  { key: "Evening", label: "evening 15–18", from: 15, to: 18 },
  { key: "Night", label: "night 19–23", from: 19, to: 23 },
];
const MONEY_LOSS = ["revenue", "rph", "pph"];

export default function PrimeTime({
  hours,
  slots,
  days,
  weekdays,
  from,
  to,
}: {
  hours: RevenueMetric[];
  slots: RevenueMetric[];
  days: number;
  weekdays: Record<string, number>;
  from: number;
  to: number;
}) {
  const [key, setKey] = useState("pax");
  const def = metricOf(key);
  const val = (m: RevenueMetric, n: number) =>
    def.value(def.count ? perDay(m, n) : m);
  const money = MONEY_UNITS.includes(def.unit);

  const byHour = useMemo(
    () => new Map(hours.map((h) => [Number(h.key), h])),
    [hours],
  );
  const bySlot = useMemo(
    () => new Map(slots.map((s) => [String(s.key), s])),
    [slots],
  );

  const hourData = Array.from({ length: 24 }, (_, h) => {
    const m = byHour.get(h) ?? emptyMetric();
    return {
      hour: String(h).padStart(2, "0"),
      value: val(m, days),
      loss: MONEY_LOSS.includes(key) && isLoss(m),
    };
  });

  // Ringkasan: slot & jam tertinggi
  const bucketVals = BUCKETS.map((b) => {
    const m = sumMetrics(
      hourData
        .map((_, h) => byHour.get(h) ?? emptyMetric())
        .filter((_, h) => h >= b.from && h <= b.to),
    );
    return { b, v: val(m, days) };
  }).filter((x) => x.v !== null);
  const best = bucketVals.sort((a, b) => (b.v ?? 0) - (a.v ?? 0))[0];
  const topHours = [...hourData]
    .filter(
      (h) => h.value !== null && (byHour.get(Number(h.hour))?.flights ?? 0) > 0,
    )
    .sort((a, b) => (b.value ?? 0) - (a.value ?? 0))
    .slice(0, 3)
    .sort((a, b) => Number(a.hour) - Number(b.hour));

  // Heatmap: sebaran warna
  const cells = WEEKDAYS.flatMap((d) =>
    BUCKETS.map((b) => {
      const m = bySlot.get(`${d}|${b.key}`);
      return { d, b: b.key, m, v: m ? val(m, weekdays[d] || 1) : null };
    }),
  );
  const nums = cells.map((c) => c.v).filter((v): v is number => v !== null);
  const isRatio = !def.count;
  // Rasio: warna disebar dari nilai terendah ke tertinggi; jumlah: dari nol
  const lo = isRatio && nums.length ? Math.min(...nums) : 0;
  const hi = isRatio && nums.length ? Math.max(...nums) : 0;
  const absMax = Math.max(...nums.map(Math.abs), 1);
  const shade = (c: (typeof cells)[number]) => {
    if (c.v === null || !c.m) return { background: "#fff" };
    const red = c.v < 0 || (MONEY_LOSS.includes(key) && isLoss(c.m));
    const t = isRatio
      ? hi - lo
        ? (c.v - lo) / (hi - lo)
        : 1
      : Math.abs(c.v) / absMax;
    const a = 0.12 + 0.88 * Math.max(0, Math.min(1, t));
    return {
      background: tint(red ? GRADIENT.lowStart : GRADIENT.highStart, a),
      color: a > 0.55 ? "#fff" : "#0f172a",
    };
  };

  const fmt = (v: number | null) =>
    def.count && !money
      ? v === null
        ? "–"
        : Math.round(v).toLocaleString("en-US")
      : def.format(v);

  return (
    <AssetPanel
      title="Prime time"
      note={`${fmtDate(ymdToDate(from))} – ${fmtDate(ymdToDate(to))} (${days} days), by departure time${def.count ? ", average per day" : ""}`}
    >
      {/* Pilihan metrik di barisnya sendiri: tidak terlipat di pojok judul */}
      <div className="self-center md:self-start">
        <AssetSegment
          label="Prime time metric"
          value={key}
          options={PRIME_METRICS.map((k) => [k, metricOf(k).label])}
          onChange={setKey}
        />
      </div>
      {best && (
        <p className="text-sm text-slate-700">
          Highest {def.label.toLowerCase()}: <b>{best.b.label}</b>,{" "}
          {fmt(best.v)}
          {def.count ? " per day" : ""}.
          {topHours.length > 0 && (
            <>
              {" "}
              Top hours: <b>{topHours.map((h) => `${h.hour}.00`).join(", ")}</b>
              .
            </>
          )}
        </p>
      )}
      <div className="grid grid-cols-1 gap-3 xl:grid-cols-2">
        {/* Per jam: di xl ikut tinggi heatmap di sebelahnya */}
        <div className="flex min-w-0 flex-col">
          <div className="h-52 xl:h-0 xl:min-h-52 xl:flex-1">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart
                data={hourData}
                margin={{ top: 8, right: 4, bottom: 0, left: 0 }}
              >
                <ChartGradients id="prime" />
                <CartesianGrid stroke={SERIES.grid} vertical={false} />
                <XAxis
                  dataKey="hour"
                  tickLine={false}
                  axisLine={false}
                  interval={1}
                  tick={{ fill: SERIES.axis, fontSize: 10 }}
                />
                <YAxis
                  width={52}
                  tickLine={false}
                  axisLine={false}
                  tick={{ fill: SERIES.axis, fontSize: 10 }}
                  tickFormatter={(v) => tickText(def, v)}
                />
                <Tooltip
                  cursor={{ fill: "rgba(11,11,11,0.05)" }}
                  content={(props) => (
                    <ChartTooltip
                      {...props}
                      title={(h) => `${h}.00`}
                      row={(v) => [def.label, fmt(v)]}
                    />
                  )}
                />
                <Bar
                  dataKey="value"
                  radius={[4, 4, 0, 0]}
                  isAnimationActive={false}
                >
                  {hourData.map((h) => (
                    <Cell
                      key={h.hour}
                      fill={
                        h.loss || (h.value ?? 0) < 0
                          ? "url(#primeLow)"
                          : "url(#primeHigh)"
                      }
                    />
                  ))}
                </Bar>
              </BarChart>
            </ResponsiveContainer>
          </div>
          {/* Label bucket di bawah jam */}
          <div
            className="grid pl-13 text-center text-[0.625rem] text-slate-500"
            style={{ gridTemplateColumns: "repeat(24,minmax(0,1fr))" }}
          >
            {BUCKETS.map((b) => (
              <span
                key={b.key}
                className="truncate border-t border-slate-300 pt-0.5"
                style={{ gridColumn: `span ${b.to - b.from + 1}` }}
              >
                {b.key} {String(b.from).padStart(2, "0")}–
                {String(b.to).padStart(2, "0")}
              </span>
            ))}
          </div>
        </div>

        {/* Heatmap hari x slot */}
        <AssetLayoutScrolly className="h-full w-full min-w-0 p-3">
          <table className="w-full border-separate border-spacing-1 text-xs">
            <thead>
              <tr>
                <th />
                {BUCKETS.map((b) => (
                  <th key={b.key} className="font-semibold text-slate-500">
                    {b.key}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {WEEKDAYS.map((d) => (
                <tr key={d}>
                  <th className="pr-1 text-left font-semibold text-slate-500">
                    {d}
                  </th>
                  {BUCKETS.map((b) => {
                    const c = cells.find((x) => x.d === d && x.b === b.key)!;
                    return (
                      <td
                        key={b.key}
                        className="h-9 rounded-md text-center font-semibold tabular-nums"
                        style={shade(c)}
                        title={`${d} ${b.key}: ${fmt(c.v)}`}
                      >
                        {c.v === null ? "–" : compact(def, c.v)}
                      </td>
                    );
                  })}
                </tr>
              ))}
            </tbody>
          </table>
          {/* Legenda skala */}
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1 pt-2 text-[0.6875rem] text-slate-500">
            <span className="inline-flex items-center gap-1.5 tabular-nums">
              {fmt(isRatio ? lo : 0)}
              <span
                className="h-2 w-20 rounded-full"
                style={{
                  background: `linear-gradient(90deg, ${tint(GRADIENT.highStart, 0.12)}, ${GRADIENT.highStart})`,
                }}
              />
              {fmt(isRatio ? hi : absMax)}
            </span>
            {MONEY_LOSS.includes(key) && (
              <span className="inline-flex items-center gap-1.5">
                <span
                  className="h-2.5 w-2.5 rounded-sm"
                  style={{ background: GRADIENT.lowStart }}
                />
                Ticket below cost
              </span>
            )}
            {def.count && <span>Average per weekday in the period</span>}
          </div>
        </AssetLayoutScrolly>
      </div>
    </AssetPanel>
  );
}

// Warna palet dengan intensitas a (0-1), dicampur putih
function tint(color: string, a: number) {
  return `color-mix(in srgb, ${color} ${Math.round(a * 100)}%, white)`;
}
function tickText(def: MetricDef, v: number) {
  if (def.unit === "percent") return `${Math.round(v * 100)}%`;
  if (MONEY_UNITS.includes(def.unit)) return def.format(v);
  return Math.round(v).toLocaleString("en-US");
}
function compact(def: MetricDef, v: number) {
  if (def.unit === "percent") return `${Math.round(v * 100)}%`;
  if (MONEY_UNITS.includes(def.unit)) return def.format(v);
  return Math.round(v).toLocaleString("en-US");
}
