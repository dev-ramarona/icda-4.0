// ============================================================
// Helper Revenue (dipakai server & client): tanggal, format angka,
// metrik turunan, dan aturan perubahan (delta). Mengikuti docs/flight.
// ============================================================

import { fmtCompact, fmtInt, fmtPercent, fmtRupiah } from "@/lib/kpi";
import { RevenueMetric } from "../../models/revenue";

// ---------- Tanggal ----------
const MONTH = [
  "Jan",
  "Feb",
  "Mar",
  "Apr",
  "May",
  "Jun",
  "Jul",
  "Aug",
  "Sep",
  "Oct",
  "Nov",
  "Dec",
];
const DAY = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];
export const WEEKDAYS = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"];

// 261031 -> Date (UTC)
export function ymdToDate(v: number): Date {
  const s = String(v).padStart(6, "0");
  return new Date(
    Date.UTC(
      2000 + Number(s.slice(0, 2)),
      Number(s.slice(2, 4)) - 1,
      Number(s.slice(4, 6)),
    ),
  );
}
export function dateToYmd(d: Date): number {
  return (
    (d.getUTCFullYear() - 2000) * 10000 +
    (d.getUTCMonth() + 1) * 100 +
    d.getUTCDate()
  );
}
// "2026-10-31" <-> Date
export function isoToDate(v: string): Date | null {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(v ?? "");
  if (!m) return null;
  return new Date(Date.UTC(Number(m[1]), Number(m[2]) - 1, Number(m[3])));
}
export function dateToIso(d: Date): string {
  return d.toISOString().slice(0, 10);
}
export const ymdToIso = (v: number) => dateToIso(ymdToDate(v));
export const isoToYmd = (v: string) => {
  const d = isoToDate(v);
  return d ? dateToYmd(d) : 0;
};
export function addDays(d: Date, n: number): Date {
  return new Date(d.getTime() + n * 86400000);
}
// "Sat, 31 Oct 2026"
export function fmtDayLong(d: Date): string {
  return `${DAY[d.getUTCDay()]}, ${d.getUTCDate()} ${MONTH[d.getUTCMonth()]} ${d.getUTCFullYear()}`;
}
// "31 Oct 2026"
export function fmtDate(d: Date): string {
  return `${d.getUTCDate()} ${MONTH[d.getUTCMonth()]} ${d.getUTCFullYear()}`;
}
// "31 Oct"
export function fmtDayMonth(d: Date): string {
  return `${d.getUTCDate()} ${MONTH[d.getUTCMonth()]}`;
}
export const dayName = (d: Date) => DAY[d.getUTCDay()];
// Senin minggu itu
export function mondayOf(d: Date): Date {
  return addDays(d, -((d.getUTCDay() + 6) % 7));
}
// Rentang tabel Aggregates: Day / Week (Senin..tanggal) / Month (tgl 1..tanggal)
export function spanRange(date: Date, span: string): [Date, Date] {
  if (span === "week") return [mondayOf(date), date];
  if (span === "month")
    return [
      new Date(Date.UTC(date.getUTCFullYear(), date.getUTCMonth(), 1)),
      date,
    ];
  return [date, date];
}
// "1–14 Oct" / "28 Sep – 4 Oct"
export function fmtRange(a: Date, b: Date): string {
  if (a.getTime() === b.getTime()) return fmtDayMonth(a);
  if (a.getUTCMonth() === b.getUTCMonth())
    return `${a.getUTCDate()}–${b.getUTCDate()} ${MONTH[b.getUTCMonth()]}`;
  return `${fmtDayMonth(a)} – ${fmtDayMonth(b)}`;
}
// 2610311505 -> "15:05"
export function fmtTime(v: unknown): string {
  const s = String(v ?? "");
  if (!/^\d{10}$/.test(s)) return "–";
  return `${s.slice(6, 8)}:${s.slice(8, 10)}`;
}

// ---------- Nama ----------
const AIRLINES: Record<string, string> = {
  JT: "Lion Air",
  ID: "Batik Air",
  IW: "Wings Air",
  IU: "Super Air Jet",
  OD: "Batik Air Malaysia",
  SL: "Thai Lion Air",
};
export const airlineName = (code: string) =>
  AIRLINES[code] ? `${code} · ${AIRLINES[code]}` : code;
// "REG Domestic" -> "Domestic"
export const regionName = (v: unknown) =>
  v ? String(v).replace(/^REG /, "") : "No region";

// ---------- Format angka: sama dengan halaman lain (lib/kpi) ----------
export const DASH = "-";
const ok = (v: unknown): v is number =>
  typeof v === "number" && Number.isFinite(v);
export const fmtNum = (v: unknown) => (ok(v) ? fmtInt(v) : DASH);
export function fmtDec(v: unknown): string {
  return ok(v)
    ? new Intl.NumberFormat("en-US", { maximumFractionDigits: 2 }).format(v)
    : DASH;
}
// Berat kargo: "12.4K kg" (ringkas, sama dengan angka lain)
export const fmtKg = (v: unknown) => (ok(v) ? `${fmtCompact(v)} kg` : DASH);
// Rasio 0-1 -> "82.4%"
export const fmtPct = (v: unknown) => (ok(v) ? fmtPercent(v * 100) : DASH);
// Rp ringkas: "Rp 5.9B" (sama dengan kartu & tabel lain)
export const fmtRp = (v: unknown) => (ok(v) ? fmtRupiah(v) : DASH);
// Rp penuh: "Rp 812,450,000" (panel detail)
export function fmtRpFull(v: unknown): string {
  if (!ok(v)) return DASH;
  return `Rp ${new Intl.NumberFormat("en-US", { maximumFractionDigits: 0 }).format(v)}`;
}

// ---------- Metrik turunan dari jumlah ----------
export const div = (a: number, b: number): number | null => (b ? a / b : null);
export const emptyMetric = (): RevenueMetric => ({
  key: null,
  flights: 0,
  cancelled: 0,
  passengers: 0,
  seats: 0,
  hours: 0,
  revenue: 0,
  nta: 0,
  yq: 0,
  yr: 0,
  cost: 0,
  profitable: 0,
  cargo: 0,
  weight: 0,
  awb: 0,
  pieces: 0,
  cargo_flights: 0,
});
export function sumMetrics(rows: RevenueMetric[]): RevenueMetric {
  const s = emptyMetric();
  for (const r of rows) {
    s.flights += r.flights;
    s.cancelled += r.cancelled;
    s.passengers += r.passengers;
    s.seats += r.seats;
    s.hours += r.hours;
    s.revenue += r.revenue;
    s.nta += r.nta;
    s.yq += r.yq;
    s.yr += r.yr;
    s.cost += r.cost;
    s.profitable += r.profitable;
    s.cargo += r.cargo ?? 0;
    s.weight += r.weight ?? 0;
    s.awb += r.awb ?? 0;
    s.pieces += r.pieces ?? 0;
    s.cargo_flights += r.cargo_flights ?? 0;
  }
  return s;
}
// Rata-rata per hari: semua jumlah dibagi n (rasio dihitung ulang setelahnya tetap sama)
export function perDay(m: RevenueMetric, n: number): RevenueMetric {
  if (!n) return m;
  const out = { ...m };
  for (const k of Object.keys(out) as (keyof RevenueMetric)[]) {
    if (typeof out[k] === "number" && k !== "key")
      (out[k] as number) = (m[k] as number) / n;
  }
  return out;
}
// Tiket di bawah biaya (aturan rugi)
export const isLoss = (m: RevenueMetric) =>
  m.cost > 0 && m.revenue - m.cost < 0;

// ---------- Delta ----------
// count: persen, points: selisih rasio (pts), amount: selisih nominal (Rp)
export type DeltaKind = "count" | "points" | "amount";
export type Good = "up" | "down" | undefined;
export function delta(
  now: number | null,
  before: number | null,
  kind: DeltaKind,
): { text: string; dir: "up" | "down" | "flat" } | null {
  if (
    now === null ||
    before === null ||
    !Number.isFinite(now) ||
    !Number.isFinite(before)
  )
    return null;
  if (kind === "count") {
    if (before === 0) return null;
    const pct = ((now - before) / Math.abs(before)) * 100;
    if (Math.abs(pct) < 0.05) return { text: "no change", dir: "flat" };
    return {
      text: `${pct > 0 ? "+" : ""}${pct.toFixed(1)}%`,
      dir: pct > 0 ? "up" : "down",
    };
  }
  if (kind === "points") {
    const pts = (now - before) * 100;
    if (Math.abs(pts) < 0.05) return { text: "no change", dir: "flat" };
    return {
      text: `${pts > 0 ? "+" : ""}${pts.toFixed(1)} pts`,
      dir: pts > 0 ? "up" : "down",
    };
  }
  const diff = now - before;
  if (before !== 0 && Math.abs(diff / before) < 0.0005)
    return { text: "no change", dir: "flat" };
  if (diff === 0) return { text: "no change", dir: "flat" };
  return {
    text: `${diff > 0 ? "+" : ""}${fmtRp(diff)}`,
    dir: diff > 0 ? "up" : "down",
  };
}
// Warna delta: hijau bagus, merah jelek, abu netral
export function deltaTone(
  dir: "up" | "down" | "flat",
  good: Good,
): "good" | "bad" | "neutral" {
  if (dir === "flat" || !good) return "neutral";
  return dir === good ? "good" : "bad";
}
