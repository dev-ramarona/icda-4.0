"use client";

import { AssetField, FIELD_TEXT } from "@/assets/field";
// Filter bar flight (sticky), dipakai Revenue, Cargo dan Manifest:
// airline (multi, double-click = hanya ini), region (opsional), origin,
// reset, periode (opsional) dan tanggal ‹ › dalam batas data. Langsung
// bereaksi, tapi data baru diambil 350 ms setelah klik terakhir.
// Mobile (< md): yang menempel hanya 1 baris (tanggal + tombol Filters);
// airline/region/origin/periode dibuka lewat tombol Filters.
// lead: pemilih utama halaman (mis. Manifest case) di awal bar, selalu
// terlihat (mobile: baris sendiri di atas). Berlaku langsung, tanpa jeda.

import { openDatePicker } from "@/assets/date";
import { AssetStickyBar } from "@/assets/sticky";
import {
  CalendarDays,
  MapPin,
  PlaneTakeoff,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  LoaderCircle,
  RotateCcw,
  SlidersHorizontal,
} from "lucide-react";
import { ReactNode, useEffect, useRef, useState } from "react";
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
} from "../revenue/lib";

const DEBOUNCE = 350;
const split = (v?: string) => (v ? v.split(",").filter(Boolean) : []);

export type FlightFilterOptions = {
  airlines: string[];
  departures: string[];
  regions?: string[]; // kosong / tidak ada = filter region disembunyikan
  min: number; // yymmdd
  max: number; // yymmdd
};
export type FlightPeriod = { key: string; label: string; title?: string };

// Parameter URL yang dikirim: d, al, rg, og, pd
export type FlightFilterParams = Record<string, string | null>;

export default function FlightFilterBar({
  options,
  date,
  airline,
  region,
  origin,
  period,
  periods,
  rangeLabel,
  pending,
  onApply,
  lead,
}: {
  options: FlightFilterOptions;
  date: string; // yyyy-mm-dd
  airline?: string;
  region?: string;
  origin?: string;
  period?: string;
  periods?: FlightPeriod[];
  rangeLabel?: string; // mis. "03 Dec - 09 Dec 2026" untuk periode > 1 hari
  pending: boolean;
  onApply: (p: FlightFilterParams) => void;
  lead?: ReactNode;
}) {
  const [state, setState] = useState({
    date,
    al: split(airline),
    rg: split(region),
    og: split(origin),
    pd: period ?? "",
  });
  const [waiting, setWaiting] = useState(false);
  const [showFilters, setShowFilters] = useState(false);
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null);
  useEffect(
    () => () => {
      if (timer.current) clearTimeout(timer.current);
    },
    [],
  );

  const update = (next: Partial<typeof state>) => {
    const merged = { ...state, ...next };
    setState(merged);
    setWaiting(true);
    if (timer.current) clearTimeout(timer.current);
    timer.current = setTimeout(() => {
      setWaiting(false);
      onApply({
        d: merged.date,
        al: merged.al.join(","),
        rg: merged.rg.join(","),
        og: merged.og.join(","),
        ...(periods ? { pd: merged.pd } : {}),
      });
    }, DEBOUNCE);
  };

  const showRegion = (options.regions?.length ?? 0) > 0;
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

  const periodChips = periods && (
    <div
      className="flex min-h-9 max-w-full items-stretch gap-0.5 overflow-x-auto rounded-lg bg-white p-0.5 ring-1 ring-slate-200"
      role="group"
      aria-label="Period"
    >
      {periods.map((p) => (
        <button
          key={p.key}
          type="button"
          title={p.title}
          aria-pressed={state.pd === p.key}
          onClick={() => update({ pd: p.key })}
          className={chip(state.pd === p.key)}
        >
          {p.label}
        </button>
      ))}
    </div>
  );

  const filters = (
    <>
      {/* Airline: di mobile satu baris yang bisa digeser */}
      <div
        className="flex min-h-9 max-w-full items-stretch gap-0.5 overflow-x-auto rounded-lg bg-white p-0.5 ring-1 ring-slate-200 md:flex-wrap md:overflow-visible"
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
        {showRegion && (
          <MultiSelect
            label="Region"
            icon={<MapPin />}
            allLabel="All regions"
            values={options.regions ?? []}
            selected={state.rg}
            display={regionName}
            onChange={(rg) => update({ rg })}
          />
        )}
        <MultiSelect
          label="Origin"
          icon={<PlaneTakeoff />}
          allLabel="All origins"
          values={options.departures}
          selected={state.og}
          onChange={(og) => update({ og })}
        />
        {active > 0 && (
          <button
            type="button"
            onClick={() => update({ al: [], rg: [], og: [] })}
            className="flex h-9 cursor-pointer items-center justify-center gap-1 rounded-lg bg-white px-2.5 text-xs font-semibold text-slate-500 ring ring-slate-200 duration-200 hover:bg-slate-50 md:px-0"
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
    <AssetStickyBar>
      <div className="relative flex flex-col gap-2 rounded-xl bg-slate-100/90 p-2 shadow-md ring shadow-slate-200 ring-white backdrop-blur-md md:flex-row md:flex-wrap md:items-center">
        {lead}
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

          {/* Periode + tanggal: di mobile tanggal mengisi sisa baris */}
          <div className="ml-auto flex min-w-0 flex-1 items-center justify-end gap-2 md:flex-none">
            {periodChips && (
              <div className="hidden md:block">{periodChips}</div>
            )}
            {rangeLabel && (
              <span className="hidden text-xs whitespace-nowrap text-slate-500 lg:inline">
                {rangeLabel}
              </span>
            )}
            <div className="flex min-w-0 flex-1 items-center gap-1 md:flex-none">
              <button
                type="button"
                onClick={() => shift(-1)}
                disabled={current <= min}
                className={ARROW}
                aria-label="Previous day"
              >
                <ChevronLeft className="h-4 w-4" />
              </button>
              <label className="relative flex h-9 min-w-0 flex-1 cursor-pointer items-center justify-center gap-2 rounded-lg bg-white px-3 text-sm font-medium text-slate-700 ring ring-slate-200 duration-200 focus-within:ring-2 focus-within:ring-sky-500 hover:bg-slate-50 md:flex-none">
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
                  aria-label={periods ? "End date" : "Date"}
                  className="absolute inset-0 cursor-pointer opacity-0"
                  min={dateToIso(min)}
                  max={dateToIso(max)}
                  value={state.date}
                  onChange={(e) =>
                    e.target.value && update({ date: e.target.value })
                  }
                  onClick={(e) => openDatePicker(e.currentTarget)}
                />
              </label>
              <button
                type="button"
                onClick={() => shift(1)}
                disabled={current >= max}
                className={ARROW}
                aria-label="Next day"
              >
                <ChevronRight className="h-4 w-4" />
              </button>
            </div>
          </div>
        </div>

        {/* Mobile: panel filter, dibuka lewat tombol Filters */}
        {showFilters && (
          <div className="flex flex-col gap-2 border-t border-slate-200 pt-2 md:hidden">
            {periodChips}
            {rangeLabel && (
              <span className="text-xs text-slate-500">{rangeLabel}</span>
            )}
            {filters}
          </div>
        )}
      </div>
    </AssetStickyBar>
  );
}

const ARROW =
  "flex h-9 w-9 shrink-0 cursor-pointer items-center justify-center rounded-lg bg-white text-slate-600 ring ring-slate-200 duration-200 hover:bg-slate-50 disabled:cursor-default disabled:opacity-40";

const chip = (active: boolean) =>
  `flex shrink-0 cursor-pointer items-center rounded-md px-2.5 text-xs font-semibold whitespace-nowrap duration-200 focus-visible:ring-2 focus-visible:ring-sky-500 focus-visible:outline-none ${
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
  icon,
}: {
  icon: React.ReactNode;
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
        className={`flex h-9 cursor-pointer items-center gap-1.5 rounded-lg px-3 text-xs font-semibold ring duration-200 ${
          selected.length
            ? "bg-sky-50 text-sky-900 ring-sky-300"
            : "bg-white text-slate-600 ring-slate-200 hover:bg-slate-50"
        }`}
      >
        <span className="flex h-4 w-4 shrink-0 text-slate-400 [&_svg]:h-4 [&_svg]:w-4">
          {icon}
        </span>
        {label}
        {selected.length > 0 && ` (${selected.length})`}
        <ChevronDown
          className={`h-3.5 w-3.5 duration-200 ${open ? "rotate-180" : ""}`}
        />
      </button>
      {open && (
        <div className="absolute inset-x-2 z-30 mt-1 rounded-xl bg-white p-2 shadow-lg ring-1 ring-slate-200 md:inset-x-auto md:left-0 md:w-72">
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
            className={`mt-1 w-full cursor-pointer rounded-md px-2 py-1.5 text-left text-sm ${selected.length === 0 ? "bg-sky-50 font-semibold text-sky-800" : "text-slate-600 hover:bg-slate-50"}`}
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
