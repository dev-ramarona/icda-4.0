import { ArrowDownRight, ArrowRight, ArrowUpRight, Info } from "lucide-react";
import type { ReactNode } from "react";
import { KpiStatus, percentChange, SERIES } from "@/lib/kpi";
import { AssetStatus } from "./status";

// Small trend line: history in muted ink, latest point in accent
function Sparkline({ values }: { values: number[] }) {
  const data = values.filter((v) => Number.isFinite(v)).slice(-12);
  if (data.length < 2) return null;
  const min = Math.min(...data);
  const max = Math.max(...data);
  const span = max - min || 1;
  const w = 100;
  const h = 28;
  const pad = 3;
  const points = data.map((v, i) => {
    const x = (i / (data.length - 1)) * w;
    const y = h - pad - ((v - min) / span) * (h - pad * 2);
    return [x, y] as const;
  });
  const last = points[points.length - 1];
  return (
    <svg
      viewBox={`0 0 ${w} ${h}`}
      preserveAspectRatio="none"
      className="h-7 w-full overflow-visible"
      aria-hidden="true"
    >
      <polyline
        points={points.map((p) => p.join(",")).join(" ")}
        fill="none"
        stroke={SERIES.muted}
        strokeWidth={2}
        strokeLinejoin="round"
        strokeLinecap="round"
        vectorEffect="non-scaling-stroke"
      />
      <circle
        cx={last[0]}
        cy={last[1]}
        r={3}
        fill={SERIES.primary}
        stroke="#fff"
        strokeWidth={1.5}
        vectorEffect="non-scaling-stroke"
      />
    </svg>
  );
}

// KPI stat tile for executives: value, change vs baseline, status, trend
export default function AssetKpi({
  label,
  value,
  previous,
  format,
  higherIsBetter = true,
  status,
  statusLabel,
  spark,
  icon,
  hint,
  baseline = "30-day avg",
}: {
  label: string;
  value: number;
  previous?: number;
  format: (v: number) => string;
  higherIsBetter?: boolean;
  status?: KpiStatus;
  statusLabel?: string;
  spark?: number[];
  icon?: ReactNode;
  hint?: string;
  baseline?: string;
}) {
  const delta = previous === undefined ? null : percentChange(value, previous);
  const direction =
    delta === null || Math.abs(delta) < 0.05
      ? "flat"
      : delta > 0
        ? "up"
        : "down";
  const good =
    direction === "flat" ? null : (direction === "up") === higherIsBetter;
  const DeltaIcon =
    direction === "up"
      ? ArrowUpRight
      : direction === "down"
        ? ArrowDownRight
        : ArrowRight;
  const deltaColor =
    good === null
      ? "text-slate-500"
      : good
        ? "text-[#006300]"
        : "text-[#d03b3b]";

  return (
    <div className="flex h-full min-w-0 flex-col gap-1.5 p-1">
      {/* Label + status */}
      <div className="flex items-start justify-between gap-2">
        <div className="flex min-w-0 items-center gap-1.5">
          {icon && (
            <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-sky-100 text-sky-800 [&>svg]:h-4 [&>svg]:w-4">
              {icon}
            </span>
          )}
          <h3 className="truncate text-sm font-semibold text-slate-600">
            {label}
          </h3>
          {hint && (
            <span title={hint} className="shrink-0 cursor-help text-slate-400">
              <Info className="h-3.5 w-3.5" aria-label={hint} />
            </span>
          )}
        </div>
        {status && status !== "none" && (
          <AssetStatus status={status} label={statusLabel} size="xs" />
        )}
      </div>

      {/* Value */}
      <p
        className="truncate text-2xl leading-tight font-semibold tracking-tight text-slate-900"
        title={format(value)}
      >
        {format(value)}
      </p>

      {/* Delta vs baseline */}
      {previous !== undefined && (
        <div className="flex flex-wrap items-center gap-x-1.5 text-xs">
          <span
            className={`inline-flex items-center font-semibold ${deltaColor}`}
          >
            <DeltaIcon className="h-3.5 w-3.5" aria-hidden="true" />
            {delta === null
              ? "n/a"
              : `${delta > 0 ? "+" : ""}${delta.toFixed(1)}%`}
          </span>
          <span className="text-slate-500">
            vs {baseline}{" "}
            <span className="font-medium">{format(previous)}</span>
          </span>
        </div>
      )}

      {/* Trend */}
      {spark && spark.length > 1 && (
        <div className="mt-auto pt-1">
          <Sparkline values={spark} />
        </div>
      )}
    </div>
  );
}
