"use client";

// Pilihan di toolbar / filter (Sort by, Station, Problem, ...): select bawaan
// browser (ramah keyboard & mobile) dengan label di dalam kontrol sebagai
// awalan, setinggi kontrol toolbar lain (lihat TOOLBAR_H). Untuk pilihan
// panjang berkelompok dengan deskripsi pakai AssetGroupPicker.

import { ChevronDown } from "lucide-react";
import { ReactNode, useId } from "react";
import { FIELD_H, FieldIcon } from "./field";

// Tinggi semua kontrol toolbar: mobile lebih besar supaya mudah disentuh
export const TOOLBAR_H = FIELD_H;
// Kotak kontrol toolbar (input, select, tombol ringan)
export const TOOLBAR_BOX = `${TOOLBAR_H} rounded-lg bg-white ring-1 ring-slate-200`;

export function AssetFilterSelect({
  label,
  value,
  options,
  onChange,
  className = "",
  disabled,
  highlight,
  icon,
}: {
  label: string;
  value: string;
  options: [string, string][]; // [nilai, teks]
  onChange: (v: string) => void;
  className?: string;
  disabled?: boolean;
  // Filter: tandai (biru) kalau bukan pilihan pertama ("All ...")
  highlight?: boolean;
  icon?: ReactNode; // default ikon "select"
}) {
  const id = useId();
  const active = !!highlight && !!value && value !== options[0]?.[0];
  return (
    <label
      htmlFor={id}
      className={`relative flex ${TOOLBAR_H} cursor-pointer items-center gap-2 rounded-lg pr-8 pl-3 ring-1 duration-200 focus-within:ring-2 focus-within:ring-sky-600 ${
        active
          ? "bg-sky-50 ring-sky-300"
          : "bg-white ring-slate-200 hover:ring-slate-300"
      } ${disabled ? "cursor-not-allowed opacity-50" : ""} ${className}`}
    >
      <FieldIcon kind="select" icon={icon} />
      <span className="shrink-0 text-xs font-semibold whitespace-nowrap text-slate-500">
        {label}
      </span>
      <select
        id={id}
        value={value}
        disabled={disabled}
        onChange={(e) => onChange(e.target.value)}
        className="absolute inset-0 cursor-pointer opacity-0 disabled:cursor-not-allowed"
      >
        {options.map(([v, text]) => (
          <option key={v} value={v}>
            {text}
          </option>
        ))}
      </select>
      <span
        className={`min-w-0 truncate text-sm font-medium ${active ? "text-sky-900" : "text-slate-800"}`}
        aria-hidden="true"
      >
        {options.find(([v]) => v === value)?.[1] ?? options[0]?.[1] ?? ""}
      </span>
      <ChevronDown
        className="pointer-events-none absolute right-2.5 h-4 w-4 text-slate-500"
        aria-hidden="true"
      />
    </label>
  );
}
