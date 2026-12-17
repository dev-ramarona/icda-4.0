"use client";

// Dropdown bersama (gaya filter Region / Origin di filter bar flight):
// tombol ber-ikon + label + jumlah terpilih, popover putih dengan daftar.
//   AssetMultiSelect  banyak pilihan: kotak cari, "All", checkbox, "Only this"
//   AssetDropdown     satu pilihan (mis. Rows per page di pagination)
// Popover menutup saat klik di luar / Escape. size "sm" = setinggi tombol
// pagination (h-7); up = popover membuka ke atas (dekat bawah halaman).

import { ChevronDown } from "lucide-react";
import { ReactNode, useEffect, useRef, useState } from "react";
import { AssetField, FIELD_TEXT } from "./field";

type Size = "md" | "sm";

// Tutup popover: klik di luar / Escape
function useDismiss(open: boolean, setOpen: (v: boolean) => void) {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!open) return;
    const outside = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node))
        setOpen(false);
    };
    const esc = (e: KeyboardEvent) => e.key === "Escape" && setOpen(false);
    document.addEventListener("mousedown", outside);
    document.addEventListener("keydown", esc);
    return () => {
      document.removeEventListener("mousedown", outside);
      document.removeEventListener("keydown", esc);
    };
  }, [open, setOpen]);
  return ref;
}

// Tombol pemicu (sama untuk multi & single)
function Trigger({
  open,
  active,
  size,
  icon,
  children,
  onClick,
  ariaLabel,
}: {
  open: boolean;
  active: boolean; // ada pilihan selain "All" (biru)
  size: Size;
  icon?: ReactNode;
  children: ReactNode;
  onClick: () => void;
  ariaLabel?: string;
}) {
  return (
    <button
      type="button"
      aria-expanded={open}
      aria-haspopup="listbox"
      aria-label={ariaLabel}
      onClick={onClick}
      className={`flex shrink-0 cursor-pointer items-center gap-1.5 rounded-lg font-semibold whitespace-nowrap ring duration-200 focus-visible:ring-2 focus-visible:ring-sky-600 focus-visible:outline-none ${
        size === "sm" ? "h-7 px-2 text-xs" : "h-9 px-3 text-xs"
      } ${
        active
          ? "bg-sky-50 text-sky-900 ring-sky-300"
          : "bg-white text-slate-600 ring-slate-200 hover:bg-slate-50"
      }`}
    >
      {icon && (
        <span className="flex h-4 w-4 shrink-0 text-slate-400 [&_svg]:h-4 [&_svg]:w-4">
          {icon}
        </span>
      )}
      {children}
      <ChevronDown
        className={`h-3.5 w-3.5 shrink-0 duration-200 ${open ? "rotate-180" : ""}`}
        aria-hidden="true"
      />
    </button>
  );
}

const POPOVER =
  "absolute z-30 rounded-xl bg-white shadow-lg ring-1 ring-slate-200";
const ITEM =
  "flex w-full cursor-pointer items-center rounded-md px-2 py-1.5 text-left text-sm duration-150";
const itemTone = (on: boolean) =>
  on
    ? "bg-sky-50 font-semibold text-sky-800"
    : "text-slate-700 hover:bg-slate-50";

// Popover multi-select dengan kotak cari, "All", dan "Only" per baris
export function AssetMultiSelect({
  label,
  allLabel,
  values,
  selected,
  display = (v) => v,
  onChange,
  icon,
}: {
  icon: ReactNode;
  label: string;
  allLabel: string;
  values: string[];
  selected: string[];
  display?: (v: string) => string;
  onChange: (v: string[]) => void;
}) {
  const [open, setOpen] = useState(false);
  const [search, setSearch] = useState("");
  const ref = useDismiss(open, setOpen);

  const shown = values.filter((v) =>
    display(v).toLowerCase().includes(search.toLowerCase()),
  );
  return (
    // Mobile: popover selebar filter bar (posisi relatif ke bar, bukan
    // tombol), jadi tidak keluar layar
    <div className="md:relative" ref={ref}>
      <Trigger
        open={open}
        active={selected.length > 0}
        size="md"
        icon={icon}
        onClick={() => setOpen((o) => !o)}
      >
        {label}
        {selected.length > 0 && ` (${selected.length})`}
      </Trigger>
      {open && (
        <div
          className={`${POPOVER} inset-x-2 mt-1 p-2 md:inset-x-auto md:left-0 md:w-72`}
        >
          <AssetField kind="search">
            <input
              autoFocus
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder={`Search ${label.toLowerCase()}...`}
              className={FIELD_TEXT}
            />
          </AssetField>
          <button
            type="button"
            onClick={() => onChange([])}
            className={`mt-1 ${ITEM} ${itemTone(selected.length === 0)}`}
          >
            {allLabel}
          </button>
          <ul className="max-h-64 overflow-auto">
            {shown.map((v) => (
              <li
                key={v}
                className={`group flex items-center justify-between rounded-md px-2 hover:bg-slate-50 ${selected.includes(v) ? "bg-sky-50/60" : ""}`}
              >
                <label className="flex flex-1 cursor-pointer items-center gap-2 py-2 text-sm text-slate-700 md:py-1.5">
                  <input
                    type="checkbox"
                    checked={selected.includes(v)}
                    onChange={() =>
                      onChange(
                        selected.includes(v)
                          ? selected.filter((x) => x !== v)
                          : [...selected, v],
                      )
                    }
                  />
                  {display(v)}
                </label>
                <button
                  type="button"
                  onClick={() => onChange([v])}
                  className="cursor-pointer py-1.5 pl-2 text-[0.6875rem] font-semibold text-sky-800 focus:opacity-100 pointer-fine:opacity-0 pointer-fine:group-hover:opacity-100"
                  aria-label={`Show only ${display(v)}`}
                >
                  Only this
                </button>
              </li>
            ))}
            {shown.length === 0 && (
              <li className="px-2 py-2 text-sm text-slate-400">No match</li>
            )}
          </ul>
        </div>
      )}
    </div>
  );
}

// Satu pilihan: tombol menampilkan nilai terpilih, popover daftar pilihan
export function AssetDropdown({
  label,
  value,
  options,
  onChange,
  icon,
  size = "md",
  up = false,
  highlight = false,
}: {
  label?: string; // awalan di tombol (mis. "Rows")
  value: string;
  options: [string, string][]; // [nilai, teks]
  onChange: (v: string) => void;
  icon?: ReactNode;
  size?: Size;
  up?: boolean; // buka ke atas
  highlight?: boolean; // biru kalau bukan pilihan pertama
}) {
  const [open, setOpen] = useState(false);
  const ref = useDismiss(open, setOpen);
  const current = options.find(([v]) => v === value)?.[1] ?? value;
  return (
    <div className="relative" ref={ref}>
      <Trigger
        open={open}
        active={highlight && value !== options[0]?.[0]}
        size={size}
        icon={icon}
        onClick={() => setOpen((o) => !o)}
        ariaLabel={label ? `${label}: ${current}` : current}
      >
        {label && <span className="font-medium text-slate-500">{label}</span>}
        <span className="text-slate-800">{current}</span>
      </Trigger>
      {open && (
        <ul
          role="listbox"
          className={`${POPOVER} left-0 max-h-64 min-w-full overflow-auto p-1.5 ${up ? "bottom-full mb-1" : "top-full mt-1"}`}
        >
          {options.map(([v, text]) => (
            <li key={v} role="option" aria-selected={v === value}>
              <button
                type="button"
                onClick={() => {
                  setOpen(false);
                  if (v !== value) onChange(v);
                }}
                className={`${ITEM} whitespace-nowrap ${itemTone(v === value)}`}
              >
                {text}
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
