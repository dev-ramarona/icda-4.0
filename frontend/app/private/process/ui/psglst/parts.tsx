"use client";

// Komponen & format bersama halaman Process (psglst, summary manifest)

import { openDatePicker } from "@/assets/date";
import { fmtYymmdd } from "@/lib/kpi";
import { AssetField, FIELD_TEXT } from "@/assets/field";

export const LABEL = "text-xs font-semibold text-slate-500";
export const BTN =
  "inline-flex h-9 cursor-pointer items-center justify-center gap-2 rounded-lg px-4 text-sm font-semibold duration-200 disabled:cursor-not-allowed disabled:opacity-40";
export const BTN_DARK = `${BTN} bg-linear-60 from-sky-800 to-gray-800 text-white hover:-translate-y-0.5 hover:shadow-md disabled:hover:translate-y-0 disabled:hover:shadow-none`;
export const BTN_LIGHT = `${BTN} bg-white text-slate-700 ring-1 ring-slate-200 hover:bg-slate-50`;
export const BTN_SMALL =
  "inline-flex h-9 cursor-pointer items-center gap-1 rounded-lg px-2.5 text-xs font-semibold ring-1 duration-200 disabled:cursor-not-allowed disabled:opacity-40";

// YYMMDDhhmm -> "07 Dec 2026 12:24"
export function fmtTimeup(v: number) {
  const s = String(v);
  if (!/^\d{10}$/.test(s)) return "-";
  return `${fmtYymmdd(s.slice(0, 6))} ${s.slice(6, 8)}:${s.slice(8, 10)}`;
}
export function fmtIso(s: string) {
  if (!s) return "-";
  const d = new Date(s);
  return isNaN(d.getTime())
    ? s
    : d.toLocaleString("en-GB", {
        day: "2-digit",
        month: "short",
        hour: "2-digit",
        minute: "2-digit",
        second: "2-digit",
      });
}
export const isoToYymmdd = (iso: string) =>
  Number(iso.slice(2).replaceAll("-", ""));
// Tanggal lokal n hari lalu, format YYYY-MM-DD
export const daysAgoIso = (n: number) => {
  const d = new Date();
  d.setDate(d.getDate() - n);
  const p = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`;
};

export function Fact({ k, v, warn }: { k: string; v: string; warn?: boolean }) {
  return (
    <div className="min-w-0">
      <dt className="text-[0.625rem] font-semibold tracking-wide text-slate-400 uppercase">
        {k}
      </dt>
      <dd
        className={`truncate font-semibold ${warn ? "text-red-700" : "text-slate-700"}`}
        title={v}
      >
        {v}
      </dd>
    </div>
  );
}

// Input tanggal: kotak standar (assets/field.tsx), ikon kalender di kiri.
// Klik di mana saja membuka kalender (openDatePicker).
export function DateField({
  value,
  onChange,
  min,
  max,
  label,
  required,
  disabled,
  className = "",
  formLabel,
}: {
  value: string;
  onChange: (v: string) => void;
  min?: string;
  max?: string;
  label?: string; // aria-label (tanpa label terlihat)
  required?: boolean;
  disabled?: boolean;
  className?: string;
  compact?: boolean; // tidak dipakai lagi: semua kolom satu ukuran
  formLabel?: string; // label di atas kotak (form)
}) {
  return (
    <AssetField
      kind="date"
      label={formLabel}
      disabled={disabled}
      className={className}
    >
      <input
        type="date"
        aria-label={formLabel ? undefined : label}
        className={`${FIELD_TEXT} cursor-pointer`}
        value={value}
        min={min}
        max={max}
        required={required}
        disabled={disabled}
        onClick={(e) => openDatePicker(e.currentTarget)}
        onChange={(e) => onChange(e.target.value)}
      />
    </AssetField>
  );
}
