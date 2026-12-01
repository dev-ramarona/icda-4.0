import { memo, useMemo } from "react";
import {
  Bar,
  CartesianGrid,
  Cell,
  Line,
  ComposedChart,
  ReferenceLine,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
  TooltipContentProps,
} from "recharts";
import { InsightTypeTrend, queryFlightType } from "../../../models/model";
import {
  AssetLayoutScrolly,
  AssetLayoutTable,
  AssetLayoutTbodym,
  AssetLayoutTbodyl,
  AssetLayoutThead,
} from "@/assets/layout";
import { LibHookMobile } from "@/lib/hook";
import { HandleQueryReplace } from "@/lib/query";
import { AssetCell } from "@/assets/cell";
import {
  columnLabel,
  fmtCompact,
  formatCell,
  KPI_TARGET,
  SERIES,
  GRADIENT,
  GRADIENT_CSS,
  STATUS_COLOR,
} from "@/lib/kpi";

// Metric options, written as the question management asks
type Metric = "rph" | "profit" | "rev" | "cargo";
const METRICS: Record<
  Metric,
  {
    label: string;
    title: string;
    bar: keyof InsightTypeTrend;
    compare?: keyof InsightTypeTrend;
    sub: keyof InsightTypeTrend;
  }
> = {
  rph: {
    label: "Revenue vs cost / hr",
    title: "Are we earning more per flight hour than it costs?",
    bar: "rph",
    compare: "cph",
    sub: "lf",
  },
  profit: {
    label: "Profit",
    title: "Profit and loss",
    bar: "profit",
    sub: "lf",
  },
  rev: {
    label: "Revenue vs cost",
    title: "Total revenue against total operating cost",
    bar: "rev",
    compare: "cost",
    sub: "flight",
  },
  cargo: {
    label: "Cargo",
    title: "Cargo revenue",
    bar: "cargo",
    sub: "flight",
  },
};

// Periode chart (dikelompokkan di backend, lihat handler_flight_trend.go)
type Period = "daily" | "dow" | "weekly" | "monthly";
const PERIODS: Record<Period, { label: string; unit: string; prefix: string }> =
  {
    daily: { label: "Daily", unit: "day", prefix: "Daily" },
    dow: { label: "Day to day", unit: "week", prefix: "Same weekday" },
    weekly: { label: "Week to week", unit: "week", prefix: "Weekly" },
    monthly: { label: "Month to month", unit: "month", prefix: "Monthly" },
  };
const plural = (n: number, unit: string) => `${n} ${unit}${n === 1 ? "" : "s"}`;

export default function TrendChartInsight({
  querys,
  dataInsight,
  expanded,
}: {
  querys: queryFlightType;
  dataInsight: InsightTypeTrend[];
  expanded: boolean;
}) {
  const metric: Metric =
    (querys.trend_metric as Metric) in METRICS
      ? (querys.trend_metric as Metric)
      : "rph";
  const cfg = METRICS[metric];
  const period: Period =
    (querys.trend_period as Period) in PERIODS
      ? (querys.trend_period as Period)
      : "daily";
  const per = PERIODS[period];
  const [queryReplace, waitPeriod] = HandleQueryReplace();

  // Mobile shows the last 10 days only
  const isMobile = LibHookMobile();
  const dataNow = useMemo(
    () => (isMobile ? dataInsight.slice(-10) : dataInsight),
    [isMobile, dataInsight],
  );

  // Days below cost / in loss (for the subtitle)
  const badDays = dataNow.filter((d) =>
    cfg.compare
      ? Number(d[cfg.bar]) < Number(d[cfg.compare])
      : metric === "profit" && d.profit < 0,
  ).length;

  // Table columns: date first, then the metric, comparison, and context
  const tableKeys = [
    "dot",
    cfg.bar,
    ...(cfg.compare ? [cfg.compare] : []),
    "profit",
    "lf",
    "flight",
    "profit_prstnc",
  ].filter((k, i, a) => a.indexOf(k) === i) as (keyof InsightTypeTrend)[];
  const tableHead = Object.fromEntries(tableKeys.map((k) => [k, ""]));

  return (
    <div className="flex h-full w-full flex-col items-center justify-center gap-3 overflow-hidden md:flex-row">
      {/* Chart and input */}
      <div
        className={`flex w-full flex-col items-start justify-center ${expanded ? "h-2/3 md:h-full" : "h-full"}`}
      >
        <div className="flex w-full flex-col items-center justify-between gap-y-2 pb-2 text-center text-slate-600 md:items-start md:text-left">
          <div>
            <div className="text-lg font-semibold">
              {per.prefix}{" "}
              {cfg.title.charAt(0).toLowerCase() + cfg.title.slice(1)}
            </div>
            <div className="text-xs text-slate-500">
              {period === "dow"
                ? `Every ${dataNow[dataNow.length - 1]?.day ?? "same weekday"}, last ${plural(dataNow.length, "week")}`
                : `Last ${plural(dataNow.length, per.unit)}`}{" "}
              up to {querys.insight_dot}
              {(cfg.compare || metric === "profit") &&
                ` · ${badDays} of ${plural(dataNow.length, period === "dow" ? "day" : per.unit)} ${
                  metric === "profit" ? "in loss" : "below cost"
                }`}
            </div>
          </div>

          {/* Period switch: tiap hari, hari yang sama tiap minggu, mingguan, bulanan */}
          <div
            className={`flex flex-wrap justify-center gap-1 rounded-lg bg-white p-0.5 ring-1 ring-slate-200 ${waitPeriod ? "opacity-60" : ""}`}
            role="tablist"
            aria-label="Trend period"
          >
            {(Object.keys(PERIODS) as Period[]).map((key) => (
              <button
                key={key}
                type="button"
                role="tab"
                aria-selected={key === period}
                onClick={() =>
                  queryReplace({ trend_period: key === "daily" ? null : key })
                }
                className={`cursor-pointer rounded-md px-2.5 py-1 text-xs font-semibold duration-200 ${
                  key === period
                    ? "bg-slate-700 text-white"
                    : "text-slate-600 hover:bg-slate-100"
                }`}
              >
                {PERIODS[key].label}
              </button>
            ))}
          </div>

          {/* Metric switch: labelled buttons instead of raw codes */}
          <div
            className="flex flex-wrap justify-center gap-1 rounded-lg bg-white p-0.5 ring-1 ring-slate-200"
            role="tablist"
            aria-label="Trend metric"
          >
            {(Object.keys(METRICS) as Metric[]).map((key) => (
              <button
                key={key}
                type="button"
                role="tab"
                aria-selected={key === metric}
                onClick={() => queryReplace({ trend_metric: key })}
                className={`cursor-pointer rounded-md px-2.5 py-1 text-xs font-semibold duration-200 ${
                  key === metric
                    ? "bg-sky-800 text-white"
                    : "text-slate-600 hover:bg-slate-100"
                }`}
              >
                {METRICS[key].label}
              </button>
            ))}
          </div>
        </div>

        {/* Legend (always present for 2+ series) */}
        <ChartLegend metric={metric} />

        <div className="h-full min-h-0 w-full">
          <MainChart data={dataNow} metric={metric} />
        </div>
      </div>

      {/* Table view */}
      <div
        className={`${expanded ? "h-1/3 w-full opacity-100 md:h-full md:w-5/12 md:p-3" : "h-0 w-0 opacity-0"} duration-300`}
      >
        <AssetLayoutScrolly className="h-full w-full p-3">
          <AssetLayoutTable>
            <AssetLayoutThead object={tableHead} stickyl={"active"} />
            <tbody>
              {[...dataNow].reverse().map((row) => (
                <tr key={row.date}>
                  {tableKeys.map((key, idx) =>
                    idx == 0 ? (
                      <AssetLayoutTbodyl key={key}>
                        {row.dot}
                        <span className="text-slate-400">{row.day}</span>
                      </AssetLayoutTbodyl>
                    ) : (
                      <AssetLayoutTbodym key={key}>
                        <span
                          className={
                            key === "profit" && row.profit < 0
                              ? "font-semibold text-[#d03b3b]"
                              : ""
                          }
                        >
                          <AssetCell name={key} value={row[key]} />
                        </span>
                      </AssetLayoutTbodym>
                    ),
                  )}
                </tr>
              ))}
            </tbody>
          </AssetLayoutTable>
        </AssetLayoutScrolly>
      </div>
    </div>
  );
}

// Legend: identity is never color alone (swatch + text)
function ChartLegend({ metric }: { metric: Metric }) {
  const cfg = METRICS[metric];
  const items: {
    swatch: string;
    label: string;
    kind: "bar" | "dashed" | "line";
  }[] = [];
  if (metric === "profit") {
    items.push({ swatch: GRADIENT_CSS.high, label: "Profit", kind: "bar" });
    items.push({ swatch: GRADIENT_CSS.low, label: "Loss", kind: "bar" });
  } else if (cfg.compare) {
    items.push({
      swatch: GRADIENT_CSS.high,
      label: `${columnLabel(cfg.bar)} (above cost)`,
      kind: "bar",
    });
    items.push({ swatch: GRADIENT_CSS.low, label: "Below cost", kind: "bar" });
    items.push({
      swatch: GRADIENT.cost,
      label: columnLabel(cfg.compare),
      kind: "dashed",
    });
  } else {
    items.push({
      swatch: GRADIENT_CSS.high,
      label: columnLabel(cfg.bar),
      kind: "bar",
    });
  }
  // LF / flights line on the right axis
  items.push({
    swatch: GRADIENT_CSS.lf,
    label: `${columnLabel(cfg.sub)} (right axis)`,
    kind: "line",
  });
  return (
    <div className="flex flex-wrap gap-x-3 gap-y-1 pb-1 text-xs text-slate-600">
      {items.map((item) => (
        <span key={item.label} className="inline-flex items-center gap-1.5">
          {item.kind === "dashed" ? (
            <svg width="16" height="8" aria-hidden="true">
              <line
                x1="0"
                y1="4"
                x2="16"
                y2="4"
                stroke={item.swatch}
                strokeWidth={2}
                strokeDasharray="4 2"
              />
            </svg>
          ) : item.kind === "line" ? (
            <span
              className="h-1 w-4 rounded-full"
              style={{ background: item.swatch }}
            />
          ) : (
            <span
              className="h-2.5 w-2.5 rounded-sm"
              style={{ background: item.swatch }}
            />
          )}
          {item.label}
        </span>
      ))}
    </div>
  );
}

// Tooltip with labels and units
function TrendTooltip({ active, payload }: TooltipContentProps) {
  if (!active || !payload?.length) return null;
  const row = payload[0].payload as InsightTypeTrend;
  return (
    <div className="rounded-lg bg-white px-3 py-2 text-xs shadow-lg ring-1 ring-slate-200">
      <div className="pb-1 font-semibold text-slate-800">
        {row.dot} · {row.day}
      </div>
      {payload.map((p) => (
        <div key={String(p.dataKey)} className="flex justify-between gap-4">
          <span className="text-slate-500">
            {columnLabel(String(p.dataKey))}
          </span>
          <span className="font-semibold text-slate-800 tabular-nums">
            {formatCell(String(p.dataKey), p.value)}
          </span>
        </div>
      ))}
    </div>
  );
}

// Axis range around the data (not from 0) so day-to-day movement is visible
function paddedDomain(
  values: number[],
  bounds?: [number, number],
): [number, number] {
  const valid = values.filter((v) => Number.isFinite(v));
  if (valid.length === 0) return bounds ?? [0, 1];
  let min = Math.min(...valid);
  let max = Math.max(...valid);
  const pad = max === min ? Math.abs(max) * 0.05 || 1 : (max - min) * 0.15;
  min -= pad;
  max += pad;
  if (bounds) {
    min = Math.max(min, bounds[0]);
    max = Math.min(max, bounds[1]);
  }
  return [min, max];
}

// Sumbu kiri (uang) untuk bar: puncak = nilai tertinggi (bar tertinggi
// menyentuh atas chart) dan dasar diturunkan BAR_BASE x rentang data di
// bawah nilai terendah. Makin besar BAR_BASE, makin tinggi semua bar
// (tetap tidak mulai dari 0 supaya naik-turun harian terlihat).
const BAR_BASE = 0.6;
function barDomain(values: number[]): [number, number] {
  if (values.length === 0) return [0, 1];
  const min = Math.min(...values);
  const max = Math.max(...values);
  if (max === min) return paddedDomain(values);
  return [min - (max - min) * BAR_BASE, max];
}

// Combined chart: money on the left axis, LF % / flights on the right axis,
// so revenue and traffic can be read together (naik-turun bersamaan)
const MainChart = memo(function MainChart({
  data,
  metric,
}: {
  data: InsightTypeTrend[];
  metric: Metric;
}) {
  const cfg = METRICS[metric];
  const isLf = cfg.sub === "lf";
  const barColor = (row: InsightTypeTrend) => {
    if (metric === "profit")
      return row.profit < 0 ? "url(#trendLow)" : "url(#trendHigh)";
    if (cfg.compare && Number(row[cfg.bar]) < Number(row[cfg.compare]))
      return "url(#trendLow)";
    return "url(#trendHigh)";
  };
  const leftValues = data
    .flatMap((row) => [
      Number(row[cfg.bar]),
      ...(cfg.compare ? [Number(row[cfg.compare])] : []),
    ])
    .filter((v) => Number.isFinite(v));
  const leftDomain = barDomain(leftValues);
  const rightDomain = paddedDomain(
    data.map((row) => Number(row[cfg.sub])),
    isLf ? [0, 100] : [0, Infinity],
  );
  return (
    <ResponsiveContainer width="100%" height="100%">
      <ComposedChart
        data={data}
        margin={{ top: 8, right: 0, bottom: 0, left: 0 }}
        barCategoryGap="20%"
      >
        {/* Gradasi asli chart */}
        <defs>
          <linearGradient id="trendHigh" x1="0" y1="0" x2="0" y2="1">
            <stop offset="50%" stopColor={GRADIENT.highStart} />
            <stop offset="100%" stopColor={GRADIENT.highEnd} />
          </linearGradient>
          <linearGradient id="trendLow" x1="0" y1="0" x2="0" y2="1">
            <stop offset="30%" stopColor={GRADIENT.lowStart} />
            <stop offset="100%" stopColor={GRADIENT.lowEnd} />
          </linearGradient>
          <linearGradient
            id="trendLf"
            gradientUnits="userSpaceOnUse"
            x1="0"
            y1="0"
            x2="0"
            y2="100%"
          >
            <stop offset="30%" stopColor={GRADIENT.lowEnd} />
            <stop offset="100%" stopColor={GRADIENT.highEnd} />
          </linearGradient>
        </defs>
        <CartesianGrid stroke={SERIES.grid} vertical={false} />
        <XAxis
          dataKey="dot"
          tickLine={false}
          axisLine={false}
          tick={{ fill: SERIES.axis, fontSize: 10 }}
          minTickGap={16}
        />
        <YAxis
          yAxisId="left"
          width={56}
          domain={leftDomain}
          allowDataOverflow
          tickLine={false}
          axisLine={false}
          tick={{ fill: SERIES.axis, fontSize: 10 }}
          tickFormatter={(v) => fmtCompact(Number(v), 0)}
        />
        <YAxis
          yAxisId="right"
          orientation="right"
          width={44}
          domain={rightDomain}
          allowDataOverflow
          tickLine={false}
          axisLine={false}
          tick={{ fill: SERIES.axis, fontSize: 10 }}
          tickFormatter={(v) =>
            isLf ? `${Math.round(Number(v))}%` : fmtCompact(Number(v), 0)
          }
        />
        <Tooltip
          content={TrendTooltip}
          cursor={{ fill: "rgba(11,11,11,0.05)" }}
        />
        <ReferenceLine yAxisId="left" y={0} stroke="#c3c2b7" />
        {isLf && (
          <ReferenceLine
            yAxisId="right"
            y={KPI_TARGET.lf.good}
            stroke={STATUS_COLOR.good}
            strokeDasharray="3 3"
            label={{
              value: `LF target ${KPI_TARGET.lf.good}%`,
              position: "insideTopRight",
              fontSize: 10,
              fill: "#52514e",
            }}
          />
        )}
        <Bar
          yAxisId="left"
          dataKey={cfg.bar}
          radius={[4, 4, 0, 0]}
          isAnimationActive={false}
        >
          {data.map((row) => (
            <Cell key={row.date} fill={barColor(row)} />
          ))}
        </Bar>
        {cfg.compare && (
          <Line
            yAxisId="left"
            type="monotone"
            dataKey={cfg.compare}
            stroke={GRADIENT.cost}
            strokeWidth={2}
            strokeDasharray="5 3"
            dot={false}
            activeDot={{ r: 4 }}
            isAnimationActive={false}
          />
        )}
        <Line
          yAxisId="right"
          type="monotone"
          dataKey={cfg.sub}
          stroke="url(#trendLf)"
          strokeWidth={4}
          dot={{ r: 3, fill: "white", strokeWidth: 3 }}
          activeDot={{ r: 5 }}
          isAnimationActive={false}
        />
      </ComposedChart>
    </ResponsiveContainer>
  );
});
