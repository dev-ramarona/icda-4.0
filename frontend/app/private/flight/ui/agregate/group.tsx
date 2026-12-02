"use client";

import { useState } from "react";
import { ArrowDown, ArrowUp, ArrowUpDown } from "lucide-react";
import { AssetLayoutScrolly } from "@/assets/layout";
import {
  fmtCompact,
  fmtInt,
  fmtPercent,
  fmtRupiah,
  fmtYymmdd,
  KPI_TARGET,
  STATUS_COLOR,
  STATUS_LABEL,
  statusByTarget,
  statusProfit,
} from "@/lib/kpi";
import { FlightReportRowType, FlightReportType } from "../../models/model";

// ============================================================
// Flight list > Per flight number: penerbangan sesuai filter Flight list
// dikelompokkan per airline + flight number (flight number join, kalau
// kosong flight number biasa). Kargo ikut ke penerbangannya (kalau user
// punya akses kargo). Urut & halaman di browser (tanpa reload).
// ============================================================

type Key = keyof FlightReportRowType;
type SortKey = Key | "flight_number";
type Column = {
  key: Key;
  label: string;
  fmt: (row: FlightReportRowType) => React.ReactNode;
  cargo?: boolean;
  hint?: string;
};

function Status({ color, label }: { color: string; label: string }) {
  return (
    <span
      className="inline-block h-2 w-2 shrink-0 rounded-full"
      style={{ background: color }}
      title={label}
      aria-label={label}
    />
  );
}

const COLUMNS: Column[] = [
  {
    key: "flight",
    label: "Flights",
    fmt: (r) => fmtInt(r.flight),
    hint: "Number of flights in the date range",
  },
  { key: "pax", label: "Pax", fmt: (r) => fmtInt(r.pax) },
  {
    key: "lf",
    label: "LF",
    fmt: (r) => {
      const s = statusByTarget(r.lf, KPI_TARGET.lf);
      return (
        <span className="inline-flex items-center gap-1.5">
          <Status color={STATUS_COLOR[s]} label={STATUS_LABEL[s]} />
          {fmtPercent(r.lf)}
        </span>
      );
    },
    hint: "Load factor = passengers / seats",
  },
  { key: "flh", label: "Flight hours", fmt: (r) => fmtCompact(r.flh) },
  { key: "rev", label: "Pax revenue", fmt: (r) => fmtRupiah(r.rev) },
  { key: "cost", label: "Cost", fmt: (r) => fmtRupiah(r.cost) },
  {
    key: "profit",
    label: "Profit / loss",
    fmt: (r) => (
      <span className="inline-flex items-center gap-1.5">
        <Status
          color={STATUS_COLOR[statusProfit(r.profit)]}
          label={r.profit >= 0 ? "Profit" : "Loss"}
        />
        {fmtRupiah(r.profit)}
      </span>
    ),
    hint: "Passenger revenue minus cost (cargo has no cost, so it is not included)",
  },
  {
    key: "rph",
    label: "Rev / hr",
    fmt: (r) => fmtRupiah(r.rph),
    hint: "Passenger revenue per flight hour",
  },
  { key: "cph", label: "Cost / hr", fmt: (r) => fmtRupiah(r.cph) },
  { key: "rpp", label: "Rev / pax", fmt: (r) => fmtRupiah(r.rpp) },
  {
    key: "profit_prstnc",
    label: "Profitable flights",
    fmt: (r) => fmtPercent(r.profit_prstnc),
    hint: "Share of flights where revenue / hour >= cost / hour",
  },
  {
    key: "cargo_cw",
    label: "Cargo weight",
    fmt: (r) => (r.cargo_flight ? `${fmtCompact(r.cargo_cw)} kg` : "-"),
    cargo: true,
    hint: "Chargeable weight carried on these flights",
  },
  {
    key: "cargo_rev",
    label: "Cargo revenue",
    fmt: (r) => (r.cargo_flight ? fmtRupiah(r.cargo_rev) : "-"),
    cargo: true,
  },
  {
    key: "total_rev",
    label: "Total revenue",
    fmt: (r) => fmtRupiah(r.total_rev),
    cargo: true,
    hint: "Passenger revenue + cargo revenue",
  },
];

const PAGE_SIZE = 20;

function Tile({ label, value }: { label: string; value: React.ReactNode }) {
  return (
    <div className="flex min-w-0 flex-col rounded-lg bg-white px-3 py-2 ring-1 ring-slate-200">
      <span className="truncate text-[0.6875rem] font-semibold text-slate-500">
        {label}
      </span>
      <span className="truncate text-base font-semibold text-slate-700">
        {value}
      </span>
    </div>
  );
}

function Message({ text }: { text: string }) {
  return (
    <AssetLayoutScrolly className="h-40 p-3">
      <div className="flex h-full items-center justify-center text-center text-slate-500">
        {text}
      </div>
    </AssetLayoutScrolly>
  );
}

export default function GroupAgregate({
  report,
}: {
  report?: { data: FlightReportType | null; error?: string };
}) {
  const [sort, sortSet] = useState<{ key: SortKey; dir: 1 | -1 }>({
    key: "flight_number",
    dir: 1,
  });
  const [page, pageSet] = useState(1);

  const data = report?.data;
  if (!data) return <Message text={report?.error ?? "Data not available."} />;
  if (data.rows.length === 0)
    return (
      <Message text="No flights found. Try changing the search filters." />
    );

  const columns = COLUMNS.filter((c) => !c.cargo || data.cargo);
  const key = sort.key;
  const rows =
    key === "flight_number"
      ? // Urutan backend: airline lalu flight number (angka)
        sort.dir === 1
        ? data.rows
        : [...data.rows].reverse()
      : [...data.rows].sort(
          (a, b) => (Number(a[key]) - Number(b[key])) * sort.dir,
        );

  const pages = Math.max(1, Math.ceil(rows.length / PAGE_SIZE));
  const current = Math.min(page, pages);
  const shown = rows.slice((current - 1) * PAGE_SIZE, current * PAGE_SIZE);
  const total = data.total;

  const toggleSort = (next: SortKey) => {
    pageSet(1);
    sortSet((prev) =>
      prev.key === next
        ? { key: next, dir: prev.dir === 1 ? -1 : 1 }
        : // angka: terbesar dulu; flight number: urut naik
          { key: next, dir: next === "flight_number" ? 1 : -1 },
    );
  };
  const sortIcon = (k: SortKey) =>
    sort.key !== k ? (
      <ArrowUpDown className="h-3 w-3 opacity-40" />
    ) : sort.dir === 1 ? (
      <ArrowUp className="h-3 w-3" />
    ) : (
      <ArrowDown className="h-3 w-3" />
    );
  const ariaSort = (k: SortKey) =>
    sort.key !== k ? "none" : sort.dir === 1 ? "ascending" : "descending";

  return (
    <div className="flex w-full flex-col gap-3">
      <div className="text-center text-xs text-slate-500">
        {fmtYymmdd(data.start)} – {fmtYymmdd(data.end)} · Grouped by joined
        flight number; flights without a join use their own number
        {data.cargo ? " · Cargo is added to the flight it flew on" : ""}
      </div>

      {/* Ringkasan */}
      <div
        className={`grid grid-cols-2 gap-2 sm:grid-cols-3 ${data.cargo ? "lg:grid-cols-8" : "lg:grid-cols-6"}`}
      >
        <Tile label="Flight numbers" value={fmtInt(data.rows.length)} />
        <Tile label="Flights" value={fmtInt(total.flight)} />
        <Tile label="Load factor" value={fmtPercent(total.lf)} />
        <Tile label="Pax revenue" value={fmtRupiah(total.rev)} />
        <Tile label="Profit / loss" value={fmtRupiah(total.profit)} />
        <Tile
          label="Profitable flights"
          value={fmtPercent(total.profit_prstnc)}
        />
        {data.cargo && (
          <>
            <Tile label="Cargo revenue" value={fmtRupiah(total.cargo_rev)} />
            <Tile label="Total revenue" value={fmtRupiah(total.total_rev)} />
          </>
        )}
      </div>

      {/* Tabel */}
      <AssetLayoutScrolly className="max-h-140 p-1">
        <table className="w-full text-sm">
          <thead>
            <tr className="h-10">
              <th
                className="sticky top-0 left-0 z-20 border-b border-slate-200 bg-slate-100 px-3 text-left text-[0.6875rem] font-semibold text-slate-500"
                aria-sort={ariaSort("flight_number")}
              >
                <button
                  type="button"
                  className="inline-flex cursor-pointer items-center gap-1"
                  onClick={() => toggleSort("flight_number")}
                >
                  Flight no. {sortIcon("flight_number")}
                </button>
              </th>
              <th className="sticky top-0 z-10 border-b border-slate-200 bg-slate-100 px-3 text-left text-[0.6875rem] font-semibold text-slate-500">
                Routes
              </th>
              {columns.map((col) => (
                <th
                  key={col.key}
                  className="sticky top-0 z-10 border-b border-slate-200 bg-slate-100 px-3 text-right text-[0.6875rem] font-semibold whitespace-nowrap text-slate-500"
                  aria-sort={ariaSort(col.key)}
                  title={col.hint}
                >
                  <button
                    type="button"
                    className="inline-flex cursor-pointer items-center gap-1"
                    onClick={() => toggleSort(col.key)}
                  >
                    {col.label} {sortIcon(col.key)}
                  </button>
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {shown.map((r) => (
              <tr
                key={r.airline + r.flight_number}
                className="bg-white text-slate-700 hover:bg-slate-50"
              >
                <td className="sticky left-0 border-b border-slate-100 bg-inherit px-3 py-2 whitespace-nowrap">
                  <div className="font-semibold">
                    {r.airline} {r.flight_number}
                  </div>
                  {r.marketing.length > 0 && (
                    <div
                      className="text-[0.6875rem] text-slate-500"
                      title="Original flight numbers joined into this flight number"
                    >
                      Join of {r.marketing.join(", ")}
                    </div>
                  )}
                </td>
                <td className="border-b border-slate-100 px-3 py-2">
                  <div className="max-w-56 text-xs">
                    {r.routes.join(", ") || "-"}
                  </div>
                  <div className="text-[0.6875rem] text-slate-500">
                    {r.days} days · {r.regions.join(", ")}
                  </div>
                </td>
                {columns.map((col) => (
                  <td
                    key={col.key}
                    className="border-b border-slate-100 px-3 py-2 text-right whitespace-nowrap tabular-nums"
                  >
                    {col.fmt(r)}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
          <tfoot>
            <tr className="font-semibold text-slate-700">
              <td className="sticky bottom-0 left-0 z-20 border-t border-slate-200 bg-slate-100 px-3 py-2">
                Total
              </td>
              <td className="sticky bottom-0 z-10 border-t border-slate-200 bg-slate-100 px-3 py-2 text-xs">
                {fmtInt(data.rows.length)} flight numbers · {total.days} days
              </td>
              {columns.map((col) => (
                <td
                  key={col.key}
                  className="sticky bottom-0 z-10 border-t border-slate-200 bg-slate-100 px-3 py-2 text-right whitespace-nowrap tabular-nums"
                >
                  {col.fmt(total)}
                </td>
              ))}
            </tr>
          </tfoot>
        </table>
      </AssetLayoutScrolly>

      {/* Halaman */}
      <div className="flex flex-wrap items-center justify-center gap-2 text-sm">
        <button
          type="button"
          className="cursor-pointer rounded-md px-3 py-1 font-semibold text-sky-800 hover:bg-white disabled:cursor-default disabled:opacity-40"
          disabled={current <= 1}
          onClick={() => pageSet(current - 1)}
        >
          Previous
        </button>
        <span className="text-slate-500">
          {(current - 1) * PAGE_SIZE + 1}–
          {Math.min(current * PAGE_SIZE, rows.length)} of {fmtInt(rows.length)}{" "}
          · page {current} of {pages}
        </span>
        <button
          type="button"
          className="cursor-pointer rounded-md px-3 py-1 font-semibold text-sky-800 hover:bg-white disabled:cursor-default disabled:opacity-40"
          disabled={current >= pages}
          onClick={() => pageSet(current + 1)}
        >
          Next
        </button>
      </div>
    </div>
  );
}
