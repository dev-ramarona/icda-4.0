"use client";

// Komponen & format bersama halaman Process (psglst, summary manifest)

import { CalendarDays } from "lucide-react";
import { fmtYymmdd } from "@/lib/kpi";

export const FIELD =
  "h-11 w-full rounded-xl bg-white px-3 text-slate-700 ring-1 ring-slate-200 outline-none focus:ring-2 focus:ring-sky-500 disabled:bg-slate-50 disabled:text-slate-400";
export const LABEL = "text-xs font-semibold text-slate-500";
export const BTN =
  "inline-flex h-11 cursor-pointer items-center justify-center gap-2 rounded-xl px-4 font-semibold duration-200 disabled:cursor-not-allowed disabled:opacity-40";
export const BTN_DARK = `${BTN} bg-linear-60 from-sky-800 to-gray-800 text-white hover:-translate-y-0.5 hover:shadow-md disabled:hover:translate-y-0 disabled:hover:shadow-none`;
export const BTN_LIGHT = `${BTN} bg-white text-slate-700 ring-1 ring-slate-200 hover:bg-slate-50`;
export const BTN_SMALL =
  "inline-flex h-8 cursor-pointer items-center gap-1 rounded-lg px-2.5 text-xs font-semibold ring-1 duration-200 disabled:cursor-not-allowed disabled:opacity-40";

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

// Input tanggal. Ikon kalender bawaan browser disembunyikan di globals.css,
// jadi picker dibuka lewat showPicker() saat input / ikon diklik (sama
// seperti AssetInput).
export function DateField({
  value,
  onChange,
  min,
  max,
  label,
  required,
  disabled,
  className = "",
}: {
  value: string;
  onChange: (v: string) => void;
  min?: string;
  max?: string;
  label?: string;
  required?: boolean;
  disabled?: boolean;
  className?: string;
}) {
  const open = (el: HTMLInputElement | null) => {
    if (!el || disabled) return;
    try {
      el.showPicker();
    } catch {}
  };
  return (
    <div className={`relative ${className}`}>
      <input
        type="date"
        aria-label={label}
        className={`${FIELD} cursor-pointer pr-10`}
        value={value}
        min={min}
        max={max}
        required={required}
        disabled={disabled}
        onClick={(e) => open(e.currentTarget)}
        onChange={(e) => onChange(e.target.value)}
      />
      <CalendarDays
        aria-hidden="true"
        className="pointer-events-none absolute top-1/2 right-3 h-4 w-4 -translate-y-1/2 text-slate-400"
      />
    </div>
  );
}
