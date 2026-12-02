"use client";

import { memo, ReactNode } from "react";
import {
  Bar,
  BarChart,
  CartesianGrid,
  LabelList,
  ResponsiveContainer,
  Tooltip,
  TooltipContentProps,
  XAxis,
  YAxis,
} from "recharts";
import { fmtCompact, fmtInt, GRADIENT, SERIES } from "@/lib/kpi";
import { CARGO_METRIC, cargoMetric, CargoMetricType } from "../model";
import { fmtCargo } from "./format";

type Row = CargoMetricType & Record<string, number | string>;

// Judul + subjudul + kontrol di atas setiap chart
export function CargoChartHead({
  title,
  subtitle,
  children,
}: {
  title: string;
  subtitle?: string;
  children?: ReactNode;
}) {
  return (
    <div className="flex w-full flex-col items-center gap-y-2 pb-2 text-center text-slate-600 md:items-start md:text-left">
      <div>
        <div className="text-lg font-semibold">{title}</div>
        {subtitle && <div className="text-xs text-slate-500">{subtitle}</div>}
      </div>
      {children && (
        <div className="flex flex-wrap justify-center gap-1.5 md:justify-start">
          {children}
        </div>
      )}
    </div>
  );
}

// Tooltip: semua ukuran untuk titik yang di-hover
function CargoTooltip({
  active,
  payload,
  labelKey,
  sublabel,
}: TooltipContentProps & {
  labelKey: string;
  sublabel?: (row: Row) => string;
}) {
  if (!active || !payload?.length) return null;
  const row = payload[0].payload as Row;
  const lines: [string, string][] = [
    [CARGO_METRIC.rev.label, fmtCargo("rev", row.rev)],
    [CARGO_METRIC.cw.label, fmtCargo("cw", row.cw)],
    [CARGO_METRIC.yield.label, fmtCargo("yield", row.yield)],
    ["Flights", fmtInt(row.flight)],
    ["AWB", fmtInt(row.awb)],
  ];
  return (
    <div className="rounded-lg bg-white px-3 py-2 text-xs shadow-lg ring-1 ring-slate-200">
      <div className="pb-1 font-semibold text-slate-800">
        {String(row[labelKey])}
        {sublabel && (
          <span className="pl-1.5 font-normal text-slate-500">
            {sublabel(row)}
          </span>
        )}
      </div>
      {lines.map(([label, value]) => (
        <div key={label} className="flex justify-between gap-4">
          <span className="text-slate-500">{label}</span>
          <span className="font-semibold text-slate-800 tabular-nums">
            {value}
          </span>
        </div>
      ))}
    </div>
  );
}

// Bar chart satu ukuran. horizontal = bar mendatar (ranking route).
export const CargoBars = memo(function CargoBars({
  id,
  data,
  labelKey,
  metric,
  horizontal,
  showLabels,
  tick,
  tickHeight,
  sublabel,
}: {
  id: string;
  data: Row[];
  labelKey: string;
  metric: cargoMetric;
  horizontal?: boolean;
  showLabels?: boolean;
  tick?: (props: {
    x?: number | string;
    y?: number | string;
    payload?: { value: string };
  }) => ReactNode;
  tickHeight?: number;
  sublabel?: (row: Row) => string;
}) {
  const valueAxis = {
    tickLine: false,
    axisLine: false,
    tick: { fill: SERIES.axis, fontSize: 10 },
    tickFormatter: (v: number) => fmtCompact(Number(v), 0),
  };
  const labelAxis = {
    dataKey: labelKey,
    tickLine: false,
    axisLine: false,
    tick: tick ?? { fill: "#52514e", fontSize: 11, fontWeight: 600 },
  };
  return (
    <ResponsiveContainer width="100%" height="100%">
      <BarChart
        data={data}
        layout={horizontal ? "vertical" : "horizontal"}
        margin={{ top: 16, right: horizontal ? 56 : 8, bottom: 0, left: 0 }}
        barCategoryGap="25%"
      >
        <defs>
          <linearGradient
            id={id}
            x1="0"
            y1="0"
            x2={horizontal ? "1" : "0"}
            y2={horizontal ? "0" : "1"}
          >
            <stop
              offset={horizontal ? "0%" : "50%"}
              stopColor={horizontal ? GRADIENT.highEnd : GRADIENT.highStart}
            />
            <stop
              offset="100%"
              stopColor={horizontal ? GRADIENT.highStart : GRADIENT.highEnd}
            />
          </linearGradient>
        </defs>
        <CartesianGrid
          stroke={SERIES.grid}
          vertical={!!horizontal}
          horizontal={!horizontal}
        />
        {horizontal ? (
          <>
            <XAxis type="number" {...valueAxis} />
            <YAxis type="category" width={72} interval={0} {...labelAxis} />
          </>
        ) : (
          <>
            <XAxis
              {...labelAxis}
              interval={tick ? 0 : "preserveStartEnd"}
              height={tickHeight ?? 30}
              minTickGap={8}
            />
            <YAxis width="auto" {...valueAxis} />
          </>
        )}
        <Tooltip
          content={(props) => (
            <CargoTooltip {...props} labelKey={labelKey} sublabel={sublabel} />
          )}
          cursor={{ fill: "rgba(11,11,11,0.05)" }}
        />
        <Bar
          dataKey={metric}
          fill={`url(#${id})`}
          radius={horizontal ? [0, 4, 4, 0] : [4, 4, 0, 0]}
          isAnimationActive={false}
        >
          {showLabels && (
            <LabelList
              dataKey={metric}
              position={horizontal ? "right" : "top"}
              fill="#52514e"
              fontSize={10}
              formatter={(v) => fmtCompact(Number(v))}
            />
          )}
        </Bar>
      </BarChart>
    </ResponsiveContainer>
  );
});
