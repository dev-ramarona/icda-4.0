"use client";

// Pemilih satu pilihan dari daftar panjang yang berkelompok (format detail,
// tab kasus manifest, ...). Tombol menampilkan pilihan aktif + jumlahnya;
// daftar berisi judul, deskripsi singkat dan badge jumlah per pilihan.
// Keyboard: panah atas/bawah, Home/End, Enter, Esc. Klik di luar = tutup.
// Pilihan sedikit (<= inlineMax) tampil langsung sebagai tombol segmented.
// Gaya toolbar: label jadi awalan di dalam tombol (bukan di atas), tinggi
// sama dengan kontrol toolbar lain (TOOLBAR_H), jadi selalu sejajar.

import { Check, ChevronDown } from "lucide-react";
import { CSSProperties, useEffect, useId, useRef, useState } from "react";
import { AssetPortal } from "./portal";
import { TOOLBAR_H } from "./select";
import { FieldIcon } from "./field";
import { ReactNode } from "react";

// Daftar dirender ke <body> (position fixed), jadi tidak terpotong / membuat
// scroll di induk yang overflow (mis. toolbar AssetLayoutScrolly). Posisi
// mengikuti tombol: di bawahnya, pindah ke atas kalau ruang bawah sempit.
const GAP = 4;
const EDGE = 8;
function placeList(el: HTMLElement): CSSProperties {
  const r = el.getBoundingClientRect();
  const vw = window.innerWidth;
  const vh = window.innerHeight;
  const width = Math.min(Math.max(r.width, 384), vw - EDGE * 2);
  const left = Math.min(Math.max(r.left, EDGE), vw - width - EDGE);
  const below = vh - r.bottom - GAP - EDGE;
  const above = r.top - GAP - EDGE;
  const cap = vh * 0.7;
  if (below < 240 && above > below)
    return {
      left,
      width,
      bottom: vh - r.top + GAP,
      maxHeight: Math.min(above, cap),
    };
  return { left, width, top: r.bottom + GAP, maxHeight: Math.min(below, cap) };
}

export type PickerItem = {
  key: string;
  label: string;
  desc?: string;
  count?: number | null; // undefined = tidak ada badge, null = sedang dihitung
  countLabel?: string; // mis. "to check", "rows"
  tone?: "alert" | "warn" | "plain"; // warna badge kalau count > 0
};
export type PickerGroup = { label: string; items: PickerItem[] };

const nf = new Intl.NumberFormat("en-US");
const compact = new Intl.NumberFormat("en-US", {
  notation: "compact",
  maximumFractionDigits: 1,
});

function Badge({ item }: { item: PickerItem }) {
  if (item.count === undefined) return null;
  if (item.count === null)
    return (
      <span
        className="h-4 w-8 animate-pulse rounded bg-slate-200"
        aria-hidden="true"
      />
    );
  const n = item.count;
  const tone =
    n > 0 && item.tone === "alert"
      ? "bg-red-50 text-red-700 ring-red-200"
      : n > 0 && item.tone === "warn"
        ? "bg-amber-50 text-amber-800 ring-amber-200"
        : "bg-slate-50 text-slate-500 ring-slate-200";
  return (
    <span
      className={`shrink-0 rounded-md px-1.5 py-0.5 text-[0.625rem] font-semibold tabular-nums ring-1 ${tone}`}
      title={`${nf.format(n)} ${item.countLabel ?? ""}`.trim()}
    >
      {n >= 10000 ? compact.format(n) : nf.format(n)}
      {item.countLabel ? ` ${item.countLabel}` : ""}
    </span>
  );
}

export function AssetGroupPicker({
  label,
  groups,
  value,
  onChange,
  inlineMax = 4,
  pending = false,
  icon,
}: {
  label: string; // awalan di dalam tombol, juga aria-label
  groups: PickerGroup[];
  value: string;
  onChange: (key: string) => void;
  inlineMax?: number;
  pending?: boolean; // sedang memuat pilihan baru (tombol diredupkan)
  icon?: ReactNode; // default ikon "select"
}) {
  const items = groups.flatMap((g) => g.items);
  const current = items.find((i) => i.key === value) ?? items[0];
  const [open, openSet] = useState(false);
  const [active, activeSet] = useState(0);
  const box = useRef<HTMLDivElement>(null);
  const list = useRef<HTMLUListElement>(null);
  const button = useRef<HTMLButtonElement>(null);
  const [pos, posSet] = useState<CSSProperties>({});
  const id = useId();

  // Tutup kalau klik di luar (tombol maupun daftar yang di-portal)
  useEffect(() => {
    if (!open) return;
    const close = (e: MouseEvent) => {
      const t = e.target as Node;
      if (!box.current?.contains(t) && !list.current?.contains(t))
        openSet(false);
    };
    document.addEventListener("mousedown", close);
    return () => document.removeEventListener("mousedown", close);
  }, [open]);

  // Ikuti tombol saat halaman / induk di-scroll atau layar berubah ukuran
  useEffect(() => {
    if (!open) return;
    const follow = (e: Event) => {
      if (e.target instanceof Node && list.current?.contains(e.target)) return;
      if (button.current) posSet(placeList(button.current));
    };
    window.addEventListener("scroll", follow, true);
    window.addEventListener("resize", follow);
    return () => {
      window.removeEventListener("scroll", follow, true);
      window.removeEventListener("resize", follow);
    };
  }, [open]);

  // Pilihan aktif terlihat saat daftar dibuka / berpindah dengan keyboard
  useEffect(() => {
    if (!open) return;
    list.current
      ?.querySelector(`[data-index="${active}"]`)
      ?.scrollIntoView({ block: "nearest" });
  }, [open, active]);

  if (!current) return null;

  const choose = (key: string) => {
    openSet(false);
    if (key !== value) onChange(key);
  };

  // Sedikit pilihan: tombol segmented biasa (dengan badge)
  if (items.length <= inlineMax) {
    return (
      <div
        className={`flex min-h-9 flex-wrap items-stretch gap-0.5 rounded-lg bg-white p-0.5 ring-1 ring-slate-200 ${pending ? "opacity-60" : ""}`}
        role="radiogroup"
        aria-label={label}
      >
        <span className="flex items-center px-2 text-xs font-semibold text-slate-500">
          {label}
        </span>
        {items.map((i) => (
          <button
            key={i.key}
            type="button"
            role="radio"
            aria-checked={i.key === current.key}
            title={i.desc}
            onClick={() => choose(i.key)}
            className={`flex cursor-pointer items-center gap-1.5 rounded-md px-2.5 text-xs font-semibold whitespace-nowrap duration-200 ${
              i.key === current.key
                ? "bg-sky-800 text-white"
                : "text-slate-600 hover:bg-slate-100"
            }`}
          >
            {i.label}
            {i.key !== current.key && <Badge item={i} />}
          </button>
        ))}
      </div>
    );
  }

  const openList = () => {
    activeSet(
      Math.max(
        0,
        items.findIndex((i) => i.key === current.key),
      ),
    );
    if (button.current) posSet(placeList(button.current));
    openSet(true);
  };
  const onKey = (e: React.KeyboardEvent) => {
    if (!open) {
      if (["ArrowDown", "ArrowUp", "Enter", " "].includes(e.key)) {
        e.preventDefault();
        openList();
      }
      return;
    }
    const last = items.length - 1;
    const move: Record<string, number> = {
      ArrowDown: Math.min(active + 1, last),
      ArrowUp: Math.max(active - 1, 0),
      Home: 0,
      End: last,
    };
    if (e.key in move) {
      e.preventDefault();
      activeSet(move[e.key]);
    } else if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      choose(items[active].key);
    } else if (e.key === "Escape" || e.key === "Tab") {
      openSet(false);
    }
  };

  let index = -1;
  return (
    <div ref={box} className="relative flex w-full md:w-auto">
      <span id={`${id}-label`} className="sr-only">
        {label}
      </span>
      <button
        ref={button}
        type="button"
        role="combobox"
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-labelledby={`${id}-label ${id}-value`}
        aria-controls={`${id}-list`}
        aria-activedescendant={open ? `${id}-opt-${active}` : undefined}
        onClick={() => (open ? openSet(false) : openList())}
        onKeyDown={onKey}
        className={`flex ${TOOLBAR_H} w-full cursor-pointer items-center gap-2 rounded-lg bg-white px-3 text-left ring-1 duration-200 focus-visible:ring-2 focus-visible:ring-sky-600 focus-visible:outline-none md:w-auto md:min-w-40 ${
          open ? "ring-sky-600" : "ring-slate-200 hover:ring-slate-300"
        } ${pending ? "opacity-60" : ""}`}
      >
        <FieldIcon kind="select" icon={icon} />
        <span
          className="shrink-0 text-xs font-semibold text-slate-500"
          aria-hidden="true"
        >
          {label}
        </span>
        <span
          id={`${id}-value`}
          className="grow text-sm font-medium text-slate-800"
        >
          {current.label}
        </span>
        <Badge item={current} />
        <ChevronDown
          className={`h-4 w-4 shrink-0 text-slate-500 duration-200 ${open ? "rotate-180" : ""}`}
          aria-hidden="true"
        />
      </button>

      {open && (
        <AssetPortal>
          <ul
            ref={list}
            id={`${id}-list`}
            role="listbox"
            aria-labelledby={`${id}-label`}
            style={pos}
            className="fixed z-40 overflow-auto overscroll-contain rounded-xl bg-white p-1 shadow-lg ring-1 ring-slate-200"
          >
            {groups
              .filter((g) => g.items.length > 0)
              .map((g) => (
                <li key={g.label} role="presentation">
                  <div className="px-2 pt-2 pb-1 text-[0.625rem] font-bold tracking-wide text-slate-400 uppercase">
                    {g.label}
                  </div>
                  <ul role="presentation">
                    {g.items.map((i) => {
                      index++;
                      const n = index;
                      const selected = i.key === current.key;
                      return (
                        <li
                          key={i.key}
                          id={`${id}-opt-${n}`}
                          data-index={n}
                          role="option"
                          aria-selected={selected}
                          onMouseEnter={() => activeSet(n)}
                          onClick={() => choose(i.key)}
                          className={`flex cursor-pointer items-start gap-2 rounded-lg px-2 py-1.5 ${
                            n === active ? "bg-slate-100" : ""
                          } ${selected ? "shadow-[inset_3px_0_0_var(--color-sky-700)]" : ""}`}
                        >
                          <Check
                            className={`mt-0.5 h-4 w-4 shrink-0 ${selected ? "text-sky-700" : "invisible"}`}
                            aria-hidden="true"
                          />
                          <span className="flex min-w-0 grow flex-col">
                            <span
                              className={`text-sm ${selected ? "font-semibold text-sky-900" : "font-medium text-slate-800"}`}
                            >
                              {i.label}
                            </span>
                            {i.desc && (
                              <span className="text-xs text-slate-500">
                                {i.desc}
                              </span>
                            )}
                          </span>
                          <Badge item={i} />
                        </li>
                      );
                    })}
                  </ul>
                </li>
              ))}
          </ul>
        </AssetPortal>
      )}
    </div>
  );
}
