"use client";

// Bentuk standar SEMUA kolom isian (teks, angka, tanggal, password, select,
// cari) di semua halaman: kotak putih rounded-lg setinggi FIELD_H, garis
// tipis, cincin biru saat fokus, ikon di kiri (selalu ada), nilai text-sm.
// Label: di form di ATAS kotak (prop label); di toolbar sebagai awalan di
// DALAM kotak (prop prefix). Tidak ada label melayang.

import {
  CalendarDays,
  Hash,
  KeyRound,
  ListFilter,
  LucideIcon,
  Mail,
  Search,
  Type,
} from "lucide-react";
import { ReactNode } from "react";

export const FIELD_H = "h-9";
export const FIELD_BOX = `flex ${FIELD_H} min-w-0 items-center gap-2 rounded-lg bg-white px-3 ring-1 ring-slate-200 duration-200 focus-within:ring-2 focus-within:ring-sky-600 has-[:disabled]:bg-slate-50`;
export const FIELD_BOX_OFF = "bg-slate-50 text-slate-400 ring-slate-200";
export const FIELD_ICON = "h-4 w-4 shrink-0 text-slate-400";
export const FIELD_TEXT =
  "w-full min-w-0 bg-transparent text-sm font-medium text-slate-800 outline-none placeholder:font-normal placeholder:text-slate-400 disabled:cursor-not-allowed disabled:text-slate-400";
export const FIELD_PREFIX =
  "shrink-0 text-xs font-semibold whitespace-nowrap text-slate-500";
export const FIELD_LABEL = "text-xs font-semibold text-slate-600";

// Ikon bawaan per jenis kolom (kalau pemakai tidak memberi ikon sendiri)
export type FieldKind =
  "text" | "number" | "date" | "password" | "email" | "search" | "select";
const KIND_ICON: Record<FieldKind, LucideIcon> = {
  text: Type,
  number: Hash,
  date: CalendarDays,
  password: KeyRound,
  email: Mail,
  search: Search,
  select: ListFilter,
};
export function FieldIcon({
  kind = "text",
  icon,
}: {
  kind?: FieldKind;
  icon?: ReactNode;
}) {
  if (icon)
    return (
      <span className={`flex ${FIELD_ICON} [&_svg]:h-4 [&_svg]:w-4`}>
        {icon}
      </span>
    );
  const Icon = KIND_ICON[kind];
  return <Icon className={FIELD_ICON} aria-hidden="true" />;
}

// Kotak kolom: ikon + (awalan) + kontrol. Dengan label = versi form.
export function AssetField({
  kind = "text",
  icon,
  label,
  prefix,
  hint,
  disabled,
  className = "",
  boxClassName = "",
  children,
}: {
  kind?: FieldKind;
  icon?: ReactNode;
  label?: ReactNode; // form: di atas kotak
  prefix?: ReactNode; // toolbar: awalan di dalam kotak
  hint?: ReactNode; // teks kecil di bawah kotak (form)
  disabled?: boolean;
  className?: string; // lebar / posisi
  boxClassName?: string;
  children: ReactNode; // <input>, <select>, <textarea> dengan FIELD_TEXT
}) {
  const box = (
    <span
      className={`${FIELD_BOX} ${disabled ? FIELD_BOX_OFF : ""} ${boxClassName}`}
    >
      <FieldIcon kind={kind} icon={icon} />
      {prefix && <span className={FIELD_PREFIX}>{prefix}</span>}
      {children}
    </span>
  );
  if (!label && !hint)
    return <label className={`flex min-w-0 ${className}`}>{box}</label>;
  return (
    <label className={`flex min-w-0 flex-col gap-1 ${className}`}>
      {label && <span className={FIELD_LABEL}>{label}</span>}
      {box}
      {hint && <span className="text-xs text-slate-500">{hint}</span>}
    </label>
  );
}
