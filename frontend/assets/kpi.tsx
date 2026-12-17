import { ArrowDownRight, ArrowRight, ArrowUpRight, Info } from "lucide-react";
import type { ReactNode } from "react";
import { GRADIENT, KpiStatus, percentChange, SERIES } from "@/lib/kpi";
import { AssetStatus } from "./status";

// Small trend line: history in muted ink, latest point in accent.
// Nilai negatif (rugi) diberi titik merah; titik terakhir merah kalau loss.
// Garis di SVG yang direntangkan (preserveAspectRatio none); titik digambar
// sebagai elemen HTML supaya tetap bulat (bukan elips) dan tidak terpotong
// di tepi (garis diberi jarak kiri-kanan).
function Sparkline({ values, loss }: { values: number[]; loss?: boolean }) {
  const data = values.filter((v) => Number.isFinite(v));
  if (data.length < 2) return null;
  const min = Math.min(...data);
  const max = Math.max(...data);
  const span = max - min || 1;
  const w = 100;
  const h = 28;
  const padY = 4;
  const padX = 3;
  const points = data.map((v, i) => {
    const x = padX + (i / (data.length - 1)) * (w - padX * 2);
    const y = h - padY - ((v - min) / span) * (h - padY * 2);
    return [x, y] as const;
  });
  const at = ([x, y]: readonly [number, number]) => ({
    left: `${(x / w) * 100}%`,
    top: `${(y / h) * 100}%`,
  });
  const lastLoss = loss || data[data.length - 1] < 0;
  return (
    <div className="relative h-7 w-full" aria-hidden="true">
      <svg
        viewBox={`0 0 ${w} ${h}`}
        preserveAspectRatio="none"
        className="h-full w-full"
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
      </svg>
      {data.map((v, i) =>
        v < 0 && i < data.length - 1 ? (
          <span
            key={i}
            className="absolute h-1 w-1 -translate-1/2 rounded-full"
            style={{ ...at(points[i]), background: GRADIENT.lowStart }}
          />
        ) : null,
      )}
      <span
        className="absolute h-2 w-2 -translate-1/2 rounded-full ring-[1.5px] ring-white"
        style={{
          ...at(points[points.length - 1]),
          background: lastLoss ? GRADIENT.lowStart : SERIES.primary,
        }}
      />
    </div>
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
  sparkRange,
  icon,
  hint,
  baseline = "30-day avg",
  deltaKind = "percent",
  neutral,
  loss,
  children,
}: {
  label: string;
  value: number;
  previous?: number;
  format: (v: number) => string;
  higherIsBetter?: boolean;
  status?: KpiStatus;
  statusLabel?: string;
  spark?: number[];
  // Tanggal awal & akhir sparkline, tampil di bawah garis
  sparkRange?: [string, string];
  icon?: ReactNode;
  hint?: string;
  baseline?: string;
  // percent: perubahan %, points: selisih nilai persen (pts), amount: selisih nominal
  deltaKind?: "percent" | "points" | "amount";
  // true = naik/turun tidak bisa dinilai baik/buruk (warna abu-abu)
  neutral?: boolean;
  // true = nilai ditampilkan merah (mis. rugi)
  loss?: boolean;
  // Isi tambahan di bawah sparkline (mis. komposisi)
  children?: ReactNode;
}) {
  const delta =
    previous === undefined
      ? null
      : deltaKind === "percent"
        ? percentChange(value, previous)
        : value - previous;
  const flat =
    delta === null ||
    delta === 0 ||
    (deltaKind !== "amount" && Math.abs(delta) < 0.05);
  const direction = flat ? "flat" : delta > 0 ? "up" : "down";
  const good =
    direction === "flat" || neutral
      ? null
      : (direction === "up") === higherIsBetter;
  const sign = delta !== null && delta > 0 ? "+" : "";
  const deltaText =
    delta === null
      ? "n/a"
      : direction === "flat"
        ? "no change"
        : deltaKind === "points"
          ? `${sign}${delta.toFixed(1)} pts`
          : deltaKind === "amount"
            ? `${sign}${format(delta)}`
            : `${sign}${delta.toFixed(1)}%`;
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
        className={`truncate text-2xl leading-tight font-semibold tracking-tight ${loss ? "text-[#d03b3b]" : "text-slate-900"}`}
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
            {deltaText}
            {direction !== "flat" && (
              <span className="sr-only">{direction}</span>
            )}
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
          <Sparkline values={spark} loss={loss} />
          {sparkRange && (
            <div className="flex justify-between text-[0.625rem] text-slate-400">
              <span>{sparkRange[0]}</span>
              <span>{sparkRange[1]}</span>
            </div>
          )}
        </div>
      )}
      {children}
    </div>
  );
}

// Dua-tiga angka pendukung di bawah kartu KPI (label kiri, nilai kanan),
// supaya tinggi kartu sebaris setara. Dipakai Flight dan Users.
export function AssetFacts({ rows }: { rows: [string, string][] }) {
  return (
    <dl className="flex flex-col gap-0.5 pt-2 text-xs">
      {rows.map(([k, v]) => (
        <div key={k} className="flex justify-between gap-2">
          <dt className="text-slate-500">{k}</dt>
          <dd className="font-semibold text-slate-700 tabular-nums">{v}</dd>
        </div>
      ))}
    </dl>
  );
}
