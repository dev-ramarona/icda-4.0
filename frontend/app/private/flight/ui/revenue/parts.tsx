"use client";

// Komponen chart Flight (delta, komposisi, tooltip, gradasi, legenda).
// Komponen tampilan umum ada di assets/panel & assets/kpi.
// Warna tidak pernah jadi satu-satunya penanda: selalu ada tanda/teks.

import { ArrowDownRight, ArrowRight, ArrowUpRight } from "lucide-react";
import type { TooltipContentProps } from "recharts";
import { GRADIENT, GRADIENT_CSS, SERIES } from "@/lib/kpi";
import { delta, DeltaKind, deltaTone, Good } from "./lib";

// Warna komposisi (NTA / YQ / YR): dari palet chart lama
export const VIZ = [GRADIENT.highStart, GRADIENT.highEnd, GRADIENT.lowEnd];

const TONE = {
  good: "text-[#006300]",
  bad: "text-[#d03b3b]",
  neutral: "text-slate-500",
};

// Perubahan: "↗ +12.3%" / "no change" (gaya sama dengan AssetKpi)
export function Delta({
  now,
  before,
  kind,
  good,
}: {
  now: number | null;
  before: number | null;
  kind: DeltaKind;
  good?: Good;
}) {
  const d = delta(now, before, kind);
  if (!d) return null;
  const Icon =
    d.dir === "up"
      ? ArrowUpRight
      : d.dir === "down"
        ? ArrowDownRight
        : ArrowRight;
  return (
    <span
      className={`inline-flex items-center text-xs font-semibold ${TONE[deltaTone(d.dir, good)]}`}
    >
      <Icon className="h-3.5 w-3.5" aria-hidden="true" />
      {d.text}
      {d.dir !== "flat" && <span className="sr-only">{d.dir}</span>}
    </span>
  );
}

// Satu total dipecah jadi maks 3 bagian (bar bertumpuk + nilai + persen)
export function Composition({
  parts,
  format,
}: {
  parts: { label: string; value: number }[];
  format: (v: number) => string;
}) {
  const total = parts.reduce((s, p) => s + Math.max(p.value, 0), 0);
  if (total <= 0) return null;
  return (
    <div className="flex flex-col gap-1.5 pt-2">
      <div className="flex h-2.5 w-full overflow-hidden rounded-full bg-white">
        {parts.map((p, i) => (
          <div
            key={p.label}
            title={`${p.label}: ${format(p.value)}`}
            style={{
              width: `${(Math.max(p.value, 0) / total) * 100}%`,
              background: VIZ[i],
            }}
            className={i > 0 ? "border-l-2 border-white" : ""}
          />
        ))}
      </div>
      <div className="flex flex-wrap gap-x-3 gap-y-0.5 text-xs text-slate-600">
        {parts.map((p, i) => (
          <span key={p.label} className="inline-flex items-center gap-1">
            <span
              className="h-2 w-2 rounded-sm"
              style={{ background: VIZ[i] }}
            />
            {p.label} <b className="tabular-nums">{format(p.value)}</b>
            <span className="text-slate-400">
              {((Math.max(p.value, 0) / total) * 100).toFixed(1)}%
            </span>
          </span>
        ))}
      </div>
    </div>
  );
}

// Tooltip chart (gaya tooltip chart lama: kotak putih, ring tipis)
export function ChartTooltip({
  active,
  payload,
  label,
  title,
  row,
}: Partial<TooltipContentProps> & {
  title?: (label: string) => string;
  // [nama, nilai] per seri
  row: (value: number | null, key: string) => [string, string];
}) {
  if (!active || !payload?.length) return null;
  return (
    <div className="rounded-lg bg-white px-3 py-2 text-xs shadow-lg ring-1 ring-slate-200">
      <div className="pb-1 font-semibold text-slate-800">
        {title ? title(String(label)) : String(label)}
      </div>
      {payload.map((p) => {
        const [name, text] = row(
          p.value === null || p.value === undefined ? null : Number(p.value),
          String(p.dataKey),
        );
        return (
          <div key={String(p.dataKey)} className="flex justify-between gap-4">
            <span className="text-slate-500">{name}</span>
            <span className="font-semibold text-slate-800 tabular-nums">
              {text}
            </span>
          </div>
        );
      })}
    </div>
  );
}

// Gaya seri chart lama: batang gradasi biru (rugi merah-kuning),
// pembanding (cost) garis merah putus-putus, garis konteks (LF) gradasi tebal
// context = garis ungu polos (metrik ke-4 / tambahan)
export type SeriesStyle = "high" | "lf" | "cost" | "context";

// Gradasi chart lama (id diberi prefix supaya unik per chart)
export function ChartGradients({ id }: { id: string }) {
  return (
    <defs>
      <linearGradient id={`${id}High`} x1="0" y1="0" x2="0" y2="1">
        <stop offset="50%" stopColor={GRADIENT.highStart} />
        <stop offset="100%" stopColor={GRADIENT.highEnd} />
      </linearGradient>
      <linearGradient id={`${id}Low`} x1="0" y1="0" x2="0" y2="1">
        <stop offset="30%" stopColor={GRADIENT.lowStart} />
        <stop offset="100%" stopColor={GRADIENT.lossEnd} />
      </linearGradient>
      <linearGradient
        id={`${id}Lf`}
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
  );
}

// Penanda legenda (sama dengan legenda chart lama): kotak untuk batang,
// garis tebal untuk garis, garis putus-putus untuk cost
export function Swatch({
  style,
  bar,
}: {
  style: SeriesStyle | null;
  bar?: boolean;
}) {
  if (style === null)
    return (
      <span className="h-2.5 w-2.5 shrink-0 rounded-full ring-1 ring-slate-300" />
    );
  if (style === "cost")
    return (
      <svg width="16" height="8" aria-hidden="true" className="shrink-0">
        <line
          x1="0"
          y1="4"
          x2="16"
          y2="4"
          stroke={GRADIENT.cost}
          strokeWidth={2}
          strokeDasharray="4 2"
        />
      </svg>
    );
  const bg =
    style === "lf"
      ? GRADIENT_CSS.lf
      : style === "context"
        ? SERIES.context
        : GRADIENT_CSS.high;
  return bar ? (
    <span
      className="h-2.5 w-2.5 shrink-0 rounded-sm"
      style={{ background: bg }}
    />
  ) : (
    <span
      className="h-1 w-4 shrink-0 rounded-full"
      style={{ background: bg }}
    />
  );
}
