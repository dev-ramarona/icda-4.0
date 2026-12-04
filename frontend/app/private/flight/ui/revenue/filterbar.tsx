"use client";

// Filter bar (sticky): airline (multi, double-click = hanya ini), region,
// origin, reset, dan tanggal ‹ › dalam batas data. Langsung bereaksi,
// tapi data baru diambil 350 ms setelah klik terakhir.
// Mobile (< md): yang menempel hanya 1 baris (tanggal + tombol Filters);
// airline/region/origin dibuka lewat tombol Filters, supaya tidak menutup
// separuh layar.

import {
  CalendarDays,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  LoaderCircle,
  RotateCcw,
  Search,
  SlidersHorizontal,
} from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { RevenueOptions } from "../../models/revenue";
import {
  addDays,
  airlineName,
  dateToIso,
  dayName,
  fmtDayLong,
  fmtDayMonth,
  isoToDate,
  regionName,
  ymdToDate,
} from "./lib";
import { useRevenueNav } from "./nav";

const DEBOUNCE = 350;
const split = (v?: string) => (v ? v.split(",").filter(Boolean) : []);

export default function FilterBar({
  options,
  date,
  airline,
  region,
  origin,
}: {
  options: RevenueOptions;
  date: string;
  airline?: string;
  region?: string;
  origin?: string;
}) {
  const { pending, go } = useRevenueNav();
  const [state, setState] = useState({
    date,
    al: split(airline),
    rg: split(region),
    og: split(origin),
  });
  const [waiting, setWaiting] = useState(false);
  const [showFilters, setShowFilters] = useState(false);
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null);

  const update = (next: Partial<typeof state>) => {
    const merged = { ...state, ...next };
    setState(merged);
    setWaiting(true);
    if (timer.current) clearTimeout(timer.current);
    timer.current = setTimeout(() => {
      setWaiting(false);
      go({
        d: merged.date,
        al: merged.al.join(","),
        rg: merged.rg.join(","),
        og: merged.og.join(","),
        pg: null,
      });
    }, DEBOUNCE);
  };

  const min = ymdToDate(options.min);
  const max = ymdToDate(options.max);
  const current = isoToDate(state.date) ?? max;
  const shift = (n: number) => {
    const d = addDays(current, n);
    if (d >= min && d <= max) update({ date: dateToIso(d) });
  };
  const toggle = (list: string[], v: string) =>
    list.includes(v) ? list.filter((x) => x !== v) : [...list, v];
  const active = state.al.length + state.rg.length + state.og.length;
  const hasFilter = active > 0;

  const filters = (
    <>
      {/* Airline: di mobile satu baris yang bisa digeser */}
      <div
        className="flex max-w-full gap-0.5 overflow-x-auto rounded-lg bg-white p-0.5 ring-1 ring-slate-200 md:flex-wrap md:overflow-visible"
        role="group"
        aria-label="Airline"
      >
        <button
          type="button"
          aria-pressed={state.al.length === 0}
          onClick={() => update({ al: [] })}
          className={chip(state.al.length === 0)}
        >
          All
        </button>
        {options.airlines.map((a) => (
          <button
            key={a}
            type="button"
            title={`${airlineName(a)}. Double-click: only this airline`}
            aria-pressed={state.al.includes(a)}
            onClick={() => update({ al: toggle(state.al, a) })}
            onDoubleClick={() => update({ al: [a] })}
            className={chip(state.al.includes(a))}
          >
            {a}
          </button>
        ))}
      </div>
      <div className="flex items-center gap-2">
        <MultiSelect
          label="Region"
          allLabel="All regions"
          values={options.regions}
          selected={state.rg}
          display={regionName}
          onChange={(rg) => update({ rg })}
        />
        <MultiSelect
          label="Origin"
          allLabel="All origins"
          values={options.departures}
          selected={state.og}
          onChange={(og) => update({ og })}
        />
        {hasFilter && (
          <button
            type="button"
            onClick={() => update({ al: [], rg: [], og: [] })}
            className="flex h-9 cursor-pointer items-center justify-center gap-1 rounded-lg bg-white px-2.5 text-xs font-semibold text-slate-500 ring ring-slate-200 duration-200 hover:bg-slate-50 md:h-8 md:w-8 md:px-0"
            aria-label="Reset airline, region and origin filters"
            title="Reset filters"
          >
            <RotateCcw className="h-4 w-4" />
            <span className="md:hidden">Reset</span>
          </button>
        )}
      </div>
    </>
  );

  return (
    <div className="sticky top-7 z-20 px-3 pt-1">
      <div className="relative flex flex-col gap-2 rounded-xl bg-slate-100/90 p-2 shadow-md ring shadow-slate-200 ring-white backdrop-blur-md md:flex-row md:flex-wrap md:items-center">
        {/* Desktop: filter di baris yang sama */}
        <div className="hidden md:contents">{filters}</div>

        {/* Baris utama: (mobile) tombol Filters + status + tanggal */}
        <div className="flex items-center gap-2 md:contents">
          <button
            type="button"
            aria-expanded={showFilters}
            onClick={() => setShowFilters((o) => !o)}
            className={`flex h-9 shrink-0 cursor-pointer items-center gap-1.5 rounded-lg px-3 text-xs font-semibold ring duration-200 md:hidden ${
              active
                ? "bg-sky-50 text-sky-900 ring-sky-300"
                : "bg-white text-slate-600 ring-slate-200"
            }`}
          >
            <SlidersHorizontal className="h-4 w-4" />
            Filters
            {active > 0 && (
              <span className="rounded-full bg-sky-800 px-1.5 text-[0.625rem] text-white">
                {active}
              </span>
            )}
            <ChevronDown
              className={`h-3.5 w-3.5 duration-200 ${showFilters ? "rotate-180" : ""}`}
            />
          </button>

          {(pending || waiting) && (
            <span
              className="flex items-center gap-1 text-xs text-slate-500"
              role="status"
            >
              <LoaderCircle
                className="h-3.5 w-3.5 animate-spin"
                aria-hidden="true"
              />
              <span className="sr-only md:not-sr-only">Updating data</span>
            </span>
          )}

          {/* Tanggal: di mobile mengisi sisa baris, label pendek */}
          <div className="ml-auto flex min-w-0 flex-1 items-center justify-end gap-1 md:flex-none">
            <button
              type="button"
              onClick={() => shift(-1)}
              disabled={current <= min}
              className="flex h-9 w-9 shrink-0 cursor-pointer items-center justify-center rounded-lg bg-white text-slate-600 ring ring-slate-200 duration-200 hover:bg-slate-50 disabled:cursor-default disabled:opacity-40 md:h-8 md:w-8"
              aria-label="Previous day"
            >
              <ChevronLeft className="h-4 w-4" />
            </button>
            <label className="relative flex h-9 min-w-0 flex-1 cursor-pointer items-center justify-center gap-2 rounded-lg bg-white px-3 text-sm font-medium text-slate-700 ring ring-slate-200 md:h-8 md:flex-none">
              <CalendarDays
                className="h-4 w-4 shrink-0 text-slate-400"
                aria-hidden="true"
              />
              <span className="truncate md:hidden">
                {dayName(current)} {fmtDayMonth(current)}
              </span>
              <span className="hidden md:inline">{fmtDayLong(current)}</span>
              <input
                type="date"
                aria-label="Date"
                className="absolute inset-0 cursor-pointer opacity-0"
                min={dateToIso(min)}
                max={dateToIso(max)}
                value={state.date}
                onChange={(e) =>
                  e.target.value && update({ date: e.target.value })
                }
                onClick={(e) =>
                  (e.currentTarget as HTMLInputElement).showPicker?.()
                }
              />
            </label>
            <button
              type="button"
              onClick={() => shift(1)}
              disabled={current >= max}
              className="flex h-9 w-9 shrink-0 cursor-pointer items-center justify-center rounded-lg bg-white text-slate-600 ring ring-slate-200 duration-200 hover:bg-slate-50 disabled:cursor-default disabled:opacity-40 md:h-8 md:w-8"
              aria-label="Next day"
            >
              <ChevronRight className="h-4 w-4" />
            </button>
          </div>
        </div>

        {/* Mobile: panel filter, dibuka lewat tombol Filters */}
        {showFilters && (
          <div className="flex flex-col gap-2 border-t border-slate-200 pt-2 md:hidden">
            {filters}
          </div>
        )}
      </div>
    </div>
  );
}

const chip = (active: boolean) =>
  `shrink-0 cursor-pointer rounded-md px-2.5 py-1.5 text-xs font-semibold whitespace-nowrap duration-200 md:py-1 focus-visible:ring-2 focus-visible:ring-sky-500 focus-visible:outline-none ${
    active ? "bg-sky-800 text-white" : "text-slate-600 hover:bg-slate-100"
  }`;

// Popover multi-select dengan kotak cari, "All", dan "Only" per baris
function MultiSelect({
  label,
  allLabel,
  values,
  selected,
  display = (v) => v,
  onChange,
}: {
  label: string;
  allLabel: string;
  values: string[];
  selected: string[];
  display?: (v: string) => string;
  onChange: (v: string[]) => void;
}) {
  const [open, setOpen] = useState(false);
  const [search, setSearch] = useState("");
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!open) return;
    const close = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node))
        setOpen(false);
    };
    const esc = (e: KeyboardEvent) => e.key === "Escape" && setOpen(false);
    document.addEventListener("mousedown", close);
    document.addEventListener("keydown", esc);
    return () => {
      document.removeEventListener("mousedown", close);
      document.removeEventListener("keydown", esc);
    };
  }, [open]);

  const shown = values.filter((v) =>
    display(v).toLowerCase().includes(search.toLowerCase()),
  );
  return (
    // Mobile: popover selebar filter bar (posisi relatif ke bar, bukan
    // tombol), jadi tidak keluar layar
    <div className="md:relative" ref={ref}>
      <button
        type="button"
        aria-expanded={open}
        onClick={() => setOpen((o) => !o)}
        className={`flex h-9 cursor-pointer items-center gap-1 rounded-lg px-3 text-xs font-semibold ring duration-200 md:h-8 ${
          selected.length
            ? "bg-sky-50 text-sky-900 ring-sky-300"
            : "bg-white text-slate-600 ring-slate-200 hover:bg-slate-50"
        }`}
      >
        {label}
        {selected.length > 0 && ` (${selected.length})`}
        <ChevronDown className="h-3.5 w-3.5" />
      </button>
      {open && (
        <div className="absolute inset-x-2 z-30 mt-1 rounded-xl bg-white p-2 shadow-lg ring-1 ring-slate-200 md:inset-x-auto md:left-0 md:w-72">
          <div className="flex items-center gap-1.5 rounded-lg bg-slate-100 px-2">
            <Search className="h-3.5 w-3.5 text-slate-400" />
            <input
              autoFocus
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder={`Search ${label.toLowerCase()}...`}
              className="h-8 w-full bg-transparent text-sm outline-none"
            />
          </div>
          <button
            type="button"
            onClick={() => onChange([])}
            className={`mt-1 w-full rounded-md px-2 py-1.5 text-left text-sm ${selected.length === 0 ? "font-semibold text-sky-800" : "text-slate-600 hover:bg-slate-50"}`}
          >
            {allLabel}
          </button>
          <ul className="max-h-64 overflow-auto">
            {shown.map((v) => (
              <li
                key={v}
                className="group flex items-center justify-between rounded-md px-2 hover:bg-slate-50"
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
                  className="py-1.5 pl-2 text-[0.6875rem] font-semibold text-sky-800 focus:opacity-100 pointer-fine:opacity-0 pointer-fine:group-hover:opacity-100"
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
