"use client";

// Komponen tampilan bersama (dipakai Flight, Users, Master): panel berjudul,
// pilihan bertombol, daftar batang berperingkat, panel bertab, chip.
// Warna tidak pernah jadi satu-satunya penanda: selalu ada tanda/teks.

import { useState } from "react";
import { GRADIENT } from "@/lib/kpi";
import { AssetLayoutFix } from "./layout";

// Batang normal / rugi (gradasi chart)
export const BAR_HIGH = `linear-gradient(90deg, ${GRADIENT.highStart}, ${GRADIENT.highEnd})`;
export const BAR_LOW = `linear-gradient(90deg, ${GRADIENT.lowStart}, ${GRADIENT.lossEnd})`;

// Kartu berjudul (sama dengan AssetLayoutFix) + catatan cara membaca
export function AssetPanel({
  title,
  note,
  children,
  className = "",
  action,
}: {
  title: string;
  note?: string;
  children: React.ReactNode;
  className?: string;
  action?: React.ReactNode;
}) {
  return (
    <AssetLayoutFix className={`min-w-0 ${className || "h-full w-full"}`}>
      <div className="flex h-full w-full flex-col gap-3">
        <div className="flex flex-col items-center gap-2 text-center text-slate-600 md:flex-row md:items-start md:justify-between md:text-left">
          <div>
            <div className="text-lg font-semibold">{title}</div>
            {note && <div className="text-xs text-slate-500">{note}</div>}
          </div>
          {action}
        </div>
        {children}
      </div>
    </AssetLayoutFix>
  );
}

// Pilihan bertombol (kelas sama dengan AssetSegmented, tapi tidak terikat URL)
export function AssetSegment({
  label,
  value,
  options,
  onChange,
  showLabel = false,
}: {
  label: string;
  showLabel?: boolean; // label tampil sebagai awalan (toolbar), bukan hanya aria
  value: string;
  options: [string, string][];
  onChange: (v: string) => void;
}) {
  return (
    <div
      className="flex min-h-9 flex-wrap items-stretch justify-center gap-0.5 rounded-lg bg-white p-0.5 ring-1 ring-slate-200"
      role="tablist"
      aria-label={label}
    >
      {showLabel && (
        <span
          className="flex items-center px-2 text-xs font-semibold text-slate-500"
          aria-hidden="true"
        >
          {label}
        </span>
      )}
      {options.map(([v, text]) => (
        <button
          key={v}
          type="button"
          role="tab"
          aria-selected={v === value}
          onClick={() => v !== value && onChange(v)}
          className={`flex cursor-pointer items-center rounded-md px-2.5 text-xs font-semibold whitespace-nowrap duration-200 ${
            v === value
              ? "bg-sky-800 text-white"
              : "text-slate-600 hover:bg-slate-100"
          }`}
        >
          {text}
        </button>
      ))}
    </div>
  );
}

export type AssetBarItem = {
  key: string;
  label: string;
  value: number;
  valueText: string;
  detail?: string;
  loss?: boolean;
  // true = nilai hijau (mis. untung)
  good?: boolean;
  active?: boolean;
};

// Batang horizontal berperingkat, terbesar di atas. 8 baris dulu.
export function AssetBarList({
  items,
  onSelect,
  max = 8,
  empty = "No data",
}: {
  items: AssetBarItem[];
  onSelect?: (key: string) => void;
  max?: number;
  empty?: string;
}) {
  const [all, setAll] = useState(false);
  if (items.length === 0)
    return <p className="py-6 text-center text-sm text-slate-500">{empty}</p>;
  const top = Math.max(...items.map((i) => Math.abs(i.value)), 1);
  const shown = all ? items : items.slice(0, max);
  return (
    <div className="flex flex-col gap-1">
      <ul
        className={`flex flex-col gap-1 ${all ? "max-h-96 overflow-auto pr-1" : ""}`}
      >
        {shown.map((i) => {
          const body = (
            <>
              <div className="flex items-baseline justify-between gap-2 text-sm">
                <span className="truncate font-semibold text-slate-700">
                  {i.label}
                </span>
                <span
                  className={`shrink-0 font-semibold tabular-nums ${i.loss ? "text-[#d03b3b]" : i.good ? "text-[#006300]" : "text-slate-800"}`}
                >
                  {i.valueText}
                </span>
              </div>
              <div className="h-1.5 w-full rounded-full bg-white">
                <div
                  className="h-1.5 rounded-full"
                  style={{
                    width: `${(Math.abs(i.value) / top) * 100}%`,
                    background: i.loss ? BAR_LOW : BAR_HIGH,
                  }}
                />
              </div>
              {i.detail && (
                <div className="text-xs text-slate-500">{i.detail}</div>
              )}
            </>
          );
          return (
            <li key={i.key}>
              {onSelect ? (
                <button
                  type="button"
                  aria-pressed={i.active}
                  onClick={() => onSelect(i.key)}
                  className={`flex w-full cursor-pointer flex-col gap-1 rounded-lg p-2 text-left duration-200 hover:bg-white focus-visible:ring-2 focus-visible:ring-sky-500 focus-visible:outline-none ${
                    i.active ? "bg-white ring-1 ring-sky-300" : ""
                  }`}
                >
                  {body}
                </button>
              ) : (
                <div className="flex flex-col gap-1 p-2">{body}</div>
              )}
            </li>
          );
        })}
      </ul>
      {items.length > max && (
        <button
          type="button"
          onClick={() => setAll((a) => !a)}
          className="cursor-pointer self-start px-2 text-xs font-semibold text-sky-800"
        >
          {all ? "Show less" : `Show all ${items.length}`}
        </button>
      )}
    </div>
  );
}

export const ASSET_CHIP =
  "rounded-lg bg-white px-2.5 py-1 text-slate-600 ring-1 ring-slate-200";

// Panel dengan tab. Semua tab ditumpuk di satu sel grid (yang tidak aktif
// disembunyikan), jadi tinggi panel = tab terpanjang: tidak melompat saat
// ganti tab. Lebih dari 30rem di-scroll di dalam panel.
export type AssetTab = {
  key: string;
  label: string;
  items: AssetBarItem[];
  onSelect: (key: string) => void;
  empty: string;
};
export function AssetTabbedList({
  title,
  note,
  tabs,
  extra,
}: {
  title: string;
  note: string;
  tabs: AssetTab[];
  // Kontrol tambahan di samping tab (mis. pilihan tampilan)
  extra?: React.ReactNode;
}) {
  const [active, setActive] = useState(tabs[0].key);
  return (
    <AssetPanel
      title={title}
      note={note}
      action={
        (extra || tabs.length > 1) && (
          <div className="flex flex-wrap items-center gap-2">
            {extra}
            {/* Satu tab saja: tanpa pilihan tab */}
            {tabs.length > 1 && (
              <AssetSegment
                label={title}
                value={active}
                options={tabs.map((t) => [
                  t.key,
                  `${t.label} (${t.items.length})`,
                ])}
                onChange={setActive}
              />
            )}
          </div>
        )
      }
    >
      {/* Tinggi area = tab terpanjang (maks 30rem), tapi scroll per tab:
          tiap tab mengisi sel yang sama dan punya overflow sendiri, jadi tab
          yang pendek tidak bisa di-scroll ke ruang kosong. */}
      <div className="grid max-h-120 min-h-0 grow grid-rows-[minmax(0,1fr)]">
        {tabs.map((t) => (
          <div
            key={t.key}
            role="tabpanel"
            aria-label={t.label}
            inert={t.key !== active}
            // Tab lama hilang seketika (opacity 0 tanpa transisi): baris
            // BarList punya duration-200 yang ikut menganimasikan visibility
            // warisan, jadi "invisible" saja membuat teks lama masih tampil
            // ~200ms dan menimpa tab baru. Tab baru fade-in + naik sedikit.
            className={`min-h-0 overflow-auto pr-1 [grid-area:1/1] ${
              t.key === active
                ? "translate-y-0 opacity-100 transition-[opacity,translate] duration-200 ease-out"
                : "pointer-events-none invisible translate-y-1 opacity-0 transition-none"
            }`}
          >
            <AssetBarList
              items={t.items}
              onSelect={t.onSelect}
              max={t.items.length}
              empty={t.empty}
            />
          </div>
        ))}
      </div>
    </AssetPanel>
  );
}
