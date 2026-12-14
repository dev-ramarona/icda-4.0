"use client";

import { AssetPortal } from "@/assets/portal";

// Aggregates Revenue: tabel dengan filter halaman yang sama. Per flight
// (penerbangan fisik) atau dikelompokkan. Kolom dari format milik role.
// Tampilan memakai komponen bersama (AssetDataTable, AssetInput,
// AssetPagination, AssetStatus) supaya sama dengan halaman lain.

import { ArrowDown, ArrowUp, ChevronRight, Search, X } from "lucide-react";
import { useRef, useState } from "react";
import { AssetDownload } from "@/assets/download";
import { AssetInput } from "@/assets/input";
import { AssetLayoutScrolly } from "@/assets/layout";
import { AssetDataTable } from "@/assets/table";
import AssetPagination from "@/assets/pagination";
import { AssetStatus } from "@/assets/status";
import {
  AggColumn,
  AggRow,
  RevenueAggregates,
  RevenueQuery,
} from "../../models/revenue";
import { ErrorBox } from "./error";
import {
  airlineName,
  DASH,
  fmtDate,
  fmtDayLong,
  fmtDec,
  fmtNum,
  fmtPct,
  fmtRp,
  fmtRpFull,
  fmtTime,
  regionName,
  ymdToDate,
  ymdToIso,
} from "./lib";
import { useRevenueNav } from "./nav";
import { BAR_HIGH, BAR_LOW, AssetSegment } from "@/assets/panel";

const GROUPS: { key: string; label: string; unit: string }[] = [
  { key: "", label: "Flight", unit: "operating flights" },
  { key: "number", label: "Flight no.", unit: "flight numbers" },
  { key: "route", label: "Route", unit: "routes" },
  { key: "airline", label: "Airline", unit: "airlines" },
  { key: "region", label: "Region", unit: "regions" },
  { key: "aircraft", label: "Aircraft", unit: "aircraft types" },
  { key: "bucket", label: "Time", unit: "time slots" },
  { key: "date", label: "Date", unit: "dates" },
];
const GROUP_FIELD: Record<string, string> = {
  number: "flight_number_operating",
  route: "route_operating",
  airline: "airline_operating",
  region: "region",
  aircraft: "aircraft_type",
  bucket: "time_bucket_operating",
  date: "date_operating",
};
// Kolom pasangan yang tampil sebagai baris kedua di sel induknya
const SECOND: Record<string, { key: string; text: (v: unknown) => string }> = {
  flights: { key: "profit_share", text: (v) => `${fmtPct(v)} profitable` },
  cancelled: { key: "cancel_rate", text: (v) => `${fmtPct(v)} cancel` },
  load_factor: {
    key: "break_even_load_factor",
    text: (v) => `break-even ${fmtPct(v)}`,
  },
  total_passenger: {
    key: "passenger_perflight",
    text: (v) => `${fmtDec(v)} / flight`,
  },
  profit_loss: {
    key: "profit_loss_perflight",
    text: (v) => `${fmtRp(v)} / flight`,
  },
  revenue_perpassenger: {
    key: "cost_perpassenger",
    text: (v) => `cost ${fmtRp(v)}`,
  },
};
const COMPACT = [
  "date_operating",
  "time_operating",
  "route_operating",
  "flight_status",
  "aircraft_type",
  "flights",
  "total_passenger",
  "load_factor",
  "total_revenue",
  "revenue_perhour",
  "cost_per_hour",
  "profit_loss",
];
const TOTAL_PRIORITY = [
  "flights",
  "profit_share",
  "total_passenger",
  "load_factor",
  "break_even_load_factor",
  "total_revenue",
  "revenue_perhour",
  "total_cost",
  "cost_per_hour",
  "profit_loss",
  "seat_empty",
  "passenger_perflight",
  "flight_hour",
  "cancelled",
  "cancel_rate",
];
// Field identitas flight sudah ada di kolom pertama / judul kartu
const FLIGHT_ID = ["airline_operating", "flight_number_operating"];

// Baris tabel grup Flight: penerbangan biasa, penerbangan join (bisa dibuka),
// sub-baris per flight marketing, atau subtotal (tampilan per marketing)
type Kind = "flight" | "joined" | "child" | "total";
type ViewRow = AggRow & { _kind?: Kind; _parent?: AggRow; _open?: boolean };

export function formatValue(
  col: AggColumn | undefined,
  v: unknown,
  full = false,
): string {
  if (v === null || v === undefined || v === "") return DASH;
  switch (col?.type) {
    case "money":
      return full ? fmtRpFull(v) : fmtRp(v);
    case "percent":
      return fmtPct(v);
    case "number":
      return fmtNum(v);
    case "decimal":
      return fmtDec(v);
    case "date":
      return fmtDate(ymdToDate(Number(v)));
    case "time":
      return fmtTime(v);
  }
  if (col?.key === "region") return regionName(v);
  return String(v);
}

// Status flight: CANCEL merah, lainnya hijau (ikon + teks)
function StatusBadge({ value }: { value: string }) {
  if (!value) return <span className="text-slate-400">{DASH}</span>;
  return (
    <AssetStatus
      status={value === "CANCEL" ? "critical" : "good"}
      label={value}
      size="xs"
    />
  );
}

// Select bergaya AssetInput (label kecil di atas), tidak terikat URL
export function FieldSelect({
  label,
  value,
  options,
  onChange,
}: {
  label: string;
  value: string;
  options: [string, string][];
  onChange: (v: string) => void;
}) {
  return (
    <label className="relative flex h-8 items-center rounded-lg bg-white px-3 ring ring-slate-200">
      <span className="pointer-events-none absolute -top-4 left-1.5 text-xs font-semibold whitespace-nowrap text-slate-500">
        {label}
      </span>
      <select
        value={value}
        onChange={(e) => onChange(e.target.value)}
        className="max-w-48 cursor-pointer bg-transparent text-sm font-medium outline-none"
      >
        {options.map(([v, text]) => (
          <option key={v} value={v}>
            {text}
          </option>
        ))}
      </select>
    </label>
  );
}

export default function Aggregates({
  data,
  error,
  query,
  downloadParams,
  canDownload,
}: {
  data: RevenueAggregates | null;
  error?: string;
  query: RevenueQuery;
  downloadParams: Record<string, string | undefined>;
  canDownload: boolean;
}) {
  const { go } = useRevenueNav();
  const [full, setFull] = useState(false);
  const [panel, setAssetPanel] = useState<AggRow | null>(null);
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const onSearch = (v: string) => {
    if (timer.current) clearTimeout(timer.current);
    timer.current = setTimeout(() => go({ q: v.trim(), pg: null }), 400);
  };

  const group = query.gb ?? "";
  const view = group === "" && query.vw === "mk" ? "mk" : "";
  const span = query.sp ?? "day";
  const status = query.st ?? "";
  const routes = query.rt ? query.rt.split(",") : [];
  const sortOptions: [string, string][] = data
    ? [
        ...(group === "" &&
        !data.columns.some((c) => c.key === "date_operating")
          ? ([["date_operating", "Date"]] as [string, string][])
          : []),
        ...data.columns.map((c) => [c.key, c.title] as [string, string]),
      ]
    : [];

  return (
    <div className="flex flex-col gap-3">
      {/* Toolbar (gaya sama dengan panel pencarian halaman lain) */}
      <AssetLayoutScrolly className="h-fit p-1">
        <div className="flex flex-wrap items-center justify-center gap-x-3 gap-y-6 px-1 pt-6 pb-1">
          <AssetSegment
            label="Table range"
            value={span}
            options={[
              ["day", "Day"],
              ["week", "Week"],
              ["month", "Month"],
            ]}
            onChange={(v) => go({ sp: v === "day" ? null : v, pg: null })}
          />
          <FieldSelect
            label="Group by"
            value={group}
            options={GROUPS.map((g) => [g.key, g.label])}
            onChange={(v) => go({ gb: v, pg: null, so: null, dr: null })}
          />
          <div className="flex items-center gap-1">
            <AssetInput
              className="h-8 w-64"
              queryKey="q"
              titleInput="Search JT-706 or SUB-UPG"
              queryVal={query.q ?? ""}
              action={(e) => onSearch(e.target.value)}
            >
              <Search className="w-4 text-slate-400" />
            </AssetInput>
            {query.q && (
              <button
                type="button"
                onClick={() => go({ q: null, pg: null })}
                className="flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg bg-white text-slate-500 ring ring-slate-200 hover:bg-slate-50"
                aria-label="Clear search"
                title="Clear search"
              >
                <X className="h-4 w-4" />
              </button>
            )}
          </div>
          {routes.length > 0 && (
            <span className="flex h-8 items-center gap-1 rounded-lg bg-white px-3 text-xs font-semibold text-sky-800 ring ring-sky-300">
              Route {routes.join(" and ")}
              <button
                type="button"
                onClick={() => go({ rt: null, pg: null })}
                className="cursor-pointer"
                aria-label="Clear route filter"
              >
                <X className="h-3.5 w-3.5" />
              </button>
            </span>
          )}
          {group === "" && (
            <AssetSegment
              label="Join flights"
              value={view}
              options={[
                ["", "Joined"],
                ["mk", "By marketing flight"],
              ]}
              onChange={(v) => go({ vw: v || null })}
            />
          )}
          <AssetSegment
            label="Status"
            value={status}
            options={[
              ["", "All"],
              ["flown", "Flown"],
              ["cancel", "Cancelled"],
            ]}
            onChange={(v) => go({ st: v, pg: null })}
          />
          <AssetSegment
            label="Columns"
            value={full ? "full" : "compact"}
            options={[
              ["compact", "Compact"],
              ["full", "Full"],
            ]}
            onChange={(v) => setFull(v === "full")}
          />
          {data && (
            <div className="flex items-center gap-1">
              <FieldSelect
                label="Sort by"
                value={data.sort}
                options={sortOptions}
                onChange={(v) => go({ so: v, pg: null })}
              />
              <button
                type="button"
                onClick={() =>
                  go({ dr: data.dir === "asc" ? "desc" : "asc", pg: null })
                }
                className="flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg bg-white text-slate-600 ring ring-slate-200 hover:bg-slate-50"
                aria-label={
                  data.dir === "asc"
                    ? "Sorted ascending, switch to descending"
                    : "Sorted descending, switch to ascending"
                }
              >
                {data.dir === "asc" ? (
                  <ArrowUp className="h-4 w-4" />
                ) : (
                  <ArrowDown className="h-4 w-4" />
                )}
              </button>
            </div>
          )}
          {canDownload && data && (
            <AssetDownload target="flight-revenue" params={downloadParams} />
          )}
        </div>
      </AssetLayoutScrolly>

      {error && <ErrorBox message={error} />}
      {data && (
        <Body
          data={data}
          group={group}
          view={view}
          full={full}
          onAssetPanel={setAssetPanel}
        />
      )}
      {panel && data && (
        <FlightAssetPanel
          row={panel}
          columns={data.columns}
          onClose={() => setAssetPanel(null)}
        />
      )}
    </div>
  );
}

function Body({
  data,
  group,
  view,
  full,
  onAssetPanel,
}: {
  data: RevenueAggregates;
  group: string;
  view: string;
  full: boolean;
  onAssetPanel: (r: AggRow) => void;
}) {
  const { go } = useRevenueNav();
  // Penerbangan join yang sedang dibuka (tampilan Joined)
  const [opened, openedSet] = useState<Set<string>>(new Set());
  const toggle = (id: string) =>
    openedSet((s) => {
      const next = new Set(s);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  // Pivot: Joined = satu baris per penerbangan (buka untuk rincian),
  // By marketing = baris per flight marketing lalu subtotal penerbangan
  const rows: ViewRow[] =
    group !== ""
      ? data.rows
      : data.rows.flatMap((r): ViewRow[] => {
          const kids = (r.children ?? []).map((c): ViewRow => ({
            ...c,
            _kind: "child",
            _parent: r,
          }));
          if (kids.length === 0) return [{ ...r, _kind: "flight" }];
          if (view === "mk") return [...kids, { ...r, _kind: "total" }];
          const open = opened.has(String(r.id));
          return open
            ? [{ ...r, _kind: "joined", _open: true }, ...kids]
            : [{ ...r, _kind: "joined" }];
        });
  const colOf = (k: string) => data.columns.find((c) => c.key === k);
  const groupField = GROUP_FIELD[group];

  // Kolom tabel: tanpa identitas flight, tanpa kolom yang jadi baris kedua
  const seconds = new Set(
    Object.entries(SECOND)
      .filter(([parent]) => colOf(parent))
      .map(([, s]) => s.key),
  );
  let cols = data.columns.filter(
    (c) =>
      !seconds.has(c.key) &&
      !(group === "" && FLIGHT_ID.includes(c.key)) &&
      c.key !== groupField,
  );
  if (!full) {
    const compact = cols.filter(
      (c) => COMPACT.includes(c.key) || c.key === data.sort,
    );
    if (compact.length > 0) cols = compact;
  }

  // Ringkasan total semua halaman
  const counters: Record<string, string> = {
    flights: "Flights flown",
    cancelled: "Cancelled",
    cancel_rate: "Cancelled (%)",
  };
  const mainTotals = TOTAL_PRIORITY.filter(
    (k) => colOf(k) || k in counters,
  ).slice(0, 10);
  const restTotals = data.columns.filter(
    (c) =>
      !["text", "date", "time", "status"].includes(c.type) &&
      !mainTotals.includes(c.key),
  );
  const typeOf = (k: string): AggColumn =>
    colOf(k) ?? {
      key: k,
      title: counters[k] ?? k,
      type: k === "cancel_rate" ? "percent" : "number",
    };

  const maxProfit = Math.max(
    ...data.rows.map((r) => Math.abs(Number(r.profit_loss) || 0)),
    1,
  );
  const maxSort = Math.max(
    ...data.rows.map((r) => Math.abs(Number(r[data.sort]) || 0)),
    1,
  );
  const unit = GROUPS.find((g) => g.key === group)?.unit ?? "rows";

  const firstLabel = (r: ViewRow) => {
    if (group === "") {
      const name = `${r.airline_operating}-${r.flight_number_operating}`;
      const n = r.children?.length ?? 0;
      if (r._kind === "child")
        return (
          <span className="flex items-center gap-1 pl-5 text-slate-600">
            <span aria-hidden="true" className="text-slate-400">
              ↳
            </span>
            {name}
            <span className="text-[0.625rem] text-slate-400">
              {fmtPct(r.share)} pax
            </span>
          </span>
        );
      if (r._kind === "total")
        return (
          <span className="flex flex-col">
            <span>Total {name}</span>
            <span className="text-[0.625rem] font-normal text-slate-500">
              {n} marketing flights joined
            </span>
          </span>
        );
      if (r._kind === "joined")
        return (
          <span className="flex items-center gap-1">
            <button
              type="button"
              onClick={(e) => {
                e.stopPropagation();
                toggle(String(r.id));
              }}
              aria-expanded={!!r._open}
              aria-label={`${r._open ? "Hide" : "Show"} marketing flights of ${name}`}
              className="-ml-1 flex h-6 w-6 cursor-pointer items-center justify-center rounded-md text-slate-500 ring-1 ring-slate-200 hover:bg-white"
            >
              <ChevronRight
                className={`h-3.5 w-3.5 duration-200 ${r._open ? "rotate-90" : ""}`}
              />
            </button>
            {name}
            <span className="rounded bg-sky-100 px-1 text-[0.625rem] font-semibold text-sky-800">
              +{n - 1} join
            </span>
          </span>
        );
      return name;
    }
    const v = r[groupField];
    if (group === "airline") return airlineName(String(v));
    if (group === "region") return regionName(v);
    if (group === "date") return fmtDayLong(ymdToDate(Number(v)));
    return v ? String(v) : "No data";
  };
  // Klik baris: flight -> panel, grup -> drill-down (aircraft & time tidak)
  const reset = { pg: null, so: null, dr: null, gb: null };
  const open = (r: ViewRow) => {
    const v = r[groupField];
    if (group === "") return onAssetPanel(r._parent ?? r);
    if (!v) return;
    if (group === "route") return go({ ...reset, rt: String(v) });
    if (group === "airline") return go({ ...reset, al: String(v) });
    if (group === "region") return go({ ...reset, rg: String(v) });
    if (group === "date")
      return go({ ...reset, d: ymdToIso(Number(v)), sp: null });
    if (group === "number")
      return go({ ...reset, q: String(v).replace(" ", "-") });
  };
  const clickable = !["aircraft", "bucket"].includes(group);

  const bar = (width: number, background: string) => (
    <div className="mt-1 h-1 w-16 rounded-full bg-white">
      <div
        className="h-1 rounded-full"
        style={{ width: `${Math.min(width, 1) * 100}%`, background }}
      />
    </div>
  );
  const cell = (r: AggRow, c: AggColumn) => {
    const v = r[c.key];
    // Sub-baris marketing: tanpa baris kedua (angka per flight / break-even)
    const second =
      (r as ViewRow)._kind !== "child" &&
      SECOND[c.key] &&
      colOf(SECOND[c.key].key)
        ? SECOND[c.key]
        : null;
    let tone = "text-slate-700";
    let extra: React.ReactNode = null;
    if (c.key === "load_factor" && typeof v === "number") {
      const be = Number(r.break_even_load_factor);
      const lossy =
        (Number.isFinite(be) && v < be) || Number(r.profit_loss) < 0;
      extra = (
        <div className="relative">
          {bar(v, lossy ? BAR_LOW : BAR_HIGH)}
          {Number.isFinite(be) && be <= 1 && (
            <div
              className="absolute top-0.5 h-2 w-0.5 bg-slate-700"
              style={{ left: `${be * 100}%` }}
              title="Break-even LF"
            />
          )}
        </div>
      );
    }
    if (c.key === "profit_loss" && typeof v === "number") {
      tone = v < 0 ? "text-[#d03b3b]" : "text-[#006300]";
      extra = bar(Math.abs(v) / maxProfit, v < 0 ? BAR_LOW : BAR_HIGH);
    }
    if (
      c.key === "revenue_perhour" &&
      typeof v === "number" &&
      typeof r.cost_per_hour === "number" &&
      v < r.cost_per_hour
    )
      tone = "text-[#d03b3b]";
    if (group !== "" && c.key === data.sort && typeof v === "number" && !extra)
      extra = bar(Math.abs(v) / maxSort, BAR_HIGH);
    const left = ["text", "status"].includes(c.type);
    return (
      <div
        className={`flex flex-col whitespace-nowrap ${left ? "items-start" : "items-end"}`}
      >
        {c.type === "status" ? (
          <StatusBadge value={String(v ?? "")} />
        ) : (
          <span className={`font-medium tabular-nums ${tone}`}>
            {formatValue(c, v)}
          </span>
        )}
        {extra}
        {second && (
          <span className="text-[0.6875rem] text-slate-500">
            {second.text(r[second.key])}
          </span>
        )}
      </div>
    );
  };

  const sortBy = (k: string) =>
    go({
      so: k,
      dr: data.sort === k && data.dir === "desc" ? "asc" : "desc",
      pg: null,
    });

  return (
    <div className="flex flex-col gap-3">
      {/* Total semua halaman */}
      <div>
        <div className="pb-2 text-center text-sm text-slate-500">
          Totals of all pages, excluding OPENCI
        </div>
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
          {mainTotals.map((k) => (
            <div
              key={k}
              className="min-w-0 rounded-xl bg-slate-100 p-3 ring ring-white"
            >
              <div className="truncate text-sm font-semibold text-slate-600">
                {typeOf(k).title}
              </div>
              <div
                className={`truncate text-xl font-semibold tracking-tight tabular-nums ${
                  k === "profit_loss" && Number(data.total[k]) < 0
                    ? "text-[#d03b3b]"
                    : "text-slate-900"
                }`}
              >
                {formatValue(typeOf(k), data.total[k])}
              </div>
            </div>
          ))}
        </div>
        {full && restTotals.length > 0 && (
          <p className="pt-2 text-center text-xs text-slate-600">
            {restTotals.map((c) => (
              <span key={c.key} className="mr-3 inline-block">
                {c.title}:{" "}
                <b className="tabular-nums">
                  {formatValue(c, data.total[c.key])}
                </b>
              </span>
            ))}
          </p>
        )}
      </div>

      {group === "" && data.rows.some((r) => r.children?.length) && (
        <p className="text-center text-xs text-slate-500">
          {view === "mk"
            ? "Joined flights are split per marketing flight with a total row. "
            : "Click ▸ on a joined flight to see each marketing flight. "}
          Seat, flight hour and cost belong to the aircraft: per marketing
          flight, LF = its pax ÷ the flight&apos;s seats, rev/hour = its revenue
          ÷ the flight hours and cost is shared by pax, so the marketing rows
          add up to the total.
        </p>
      )}
      <AssetDataTable
        rows={rows}
        rowKey={(r, i) => `${(r as ViewRow)._kind ?? ""}-${String(r.id ?? i)}`}
        rowClass={(r) => {
          const k = (r as ViewRow)._kind;
          if (k === "child") return "bg-white/50 text-[0.8125rem]";
          if (k === "total") return "bg-sky-50 font-semibold";
          if (k === "joined" && (r as ViewRow)._open) return "bg-sky-50/60";
          return "";
        }}
        empty="No flights match this filter."
        first={{
          title:
            group === ""
              ? "Flight"
              : (GROUPS.find((g) => g.key === group)?.label ?? ""),
          render: firstLabel,
        }}
        columns={cols.map((c) => {
          const second =
            SECOND[c.key] && colOf(SECOND[c.key].key) ? SECOND[c.key] : null;
          return {
            key: c.key,
            title: c.title,
            align: ["text", "status"].includes(c.type) ? "left" : "right",
            sub: second
              ? { key: second.key, title: colOf(second.key)?.title ?? "" }
              : undefined,
            render: (r: AggRow) => cell(r, c),
          };
        })}
        sort={{ key: data.sort, dir: data.dir, onSort: sortBy }}
        onRowClick={clickable ? open : undefined}
        card={{
          badge:
            group === ""
              ? (r) => <StatusBadge value={String(r.flight_status ?? "")} />
              : undefined,
          meta:
            group === ""
              ? (r) =>
                  `${fmtDate(ymdToDate(Number(r.date_operating)))} · ${fmtTime(r.time_operating)} · ${String(r.departure ?? "")} · ${String(r.route_operating ?? "")}`
              : undefined,
          columns: cols
            .map((c) => c.key)
            .filter(
              (k) =>
                !(
                  group === "" &&
                  [
                    "date_operating",
                    "time_operating",
                    "route_operating",
                    "flight_status",
                    "departure",
                  ].includes(k)
                ),
            ),
        }}
      />

      <div className="text-center text-sm text-slate-500">
        {fmtNum(data.total_rows)} {unit}
      </div>
      <AssetPagination
        total={data.total_rows}
        limit={data.limit}
        currentPage={data.page}
        queryKey="pg"
      />
    </div>
  );
}

// AssetPanel samping satu flight: semua kolom format (nilai penuh) + flight marketing
function FlightAssetPanel({
  row,
  columns,
  onClose,
}: {
  row: AggRow;
  columns: AggColumn[];
  onClose: () => void;
}) {
  const showPax = columns.some((c) => c.key === "total_passenger");
  const showRev = columns.some((c) => c.key === "total_revenue");
  const marketing = row.marketing ?? [];
  return (
    <AssetPortal>
      <div
        className="fixed inset-0 z-60 flex justify-end bg-slate-900/30 backdrop-blur-xs"
        onClick={onClose}
        onKeyDown={(e) => e.key === "Escape" && onClose()}
      >
        <aside
          role="dialog"
          aria-modal="true"
          aria-label="Flight detail"
          onClick={(e) => e.stopPropagation()}
          className="flex h-full w-full max-w-md flex-col gap-3 overflow-auto bg-slate-50 p-3 shadow-xl"
        >
          <div className="flex items-start justify-between gap-2 rounded-xl bg-slate-100 p-3 ring ring-white">
            <div>
              <h2 className="text-lg font-semibold text-slate-800">
                {String(row.airline_operating)}-
                {String(row.flight_number_operating)} ·{" "}
                {String(row.route_operating ?? "")}
              </h2>
              <p className="text-sm text-slate-500">
                {fmtDayLong(ymdToDate(Number(row.date_operating)))}, departs{" "}
                {fmtTime(row.time_operating)}
              </p>
            </div>
            <button
              type="button"
              onClick={onClose}
              autoFocus
              aria-label="Close"
              className="cursor-pointer rounded-lg p-1 text-slate-500 hover:bg-white"
            >
              <X className="h-5 w-5" />
            </button>
          </div>
          <dl className="grid grid-cols-2 gap-x-3 gap-y-1.5 rounded-xl bg-slate-100 p-3 text-sm ring ring-white">
            {columns.map((c) => (
              <div key={c.key} className="contents">
                <dt className="text-slate-500">{c.title}</dt>
                <dd className="text-right font-medium text-slate-800 tabular-nums">
                  {c.type === "status" ? (
                    <StatusBadge value={String(row[c.key] ?? "")} />
                  ) : (
                    formatValue(c, row[c.key], true)
                  )}
                </dd>
              </div>
            ))}
          </dl>
          <div className="rounded-xl bg-slate-100 p-3 ring ring-white">
            <h3 className="pb-2 text-sm font-semibold text-slate-600">
              Marketing flights ({marketing.length})
            </h3>
            <ul className="flex flex-col divide-y divide-slate-200">
              {marketing.map((m, i) => (
                <li
                  key={`${m.number}-${i}`}
                  className="flex items-center justify-between gap-2 py-1.5 text-sm"
                >
                  <span className="font-semibold text-slate-700">
                    {String(row.airline_operating)}-{m.number}
                  </span>
                  <StatusBadge value={m.status} />
                  {showPax && (
                    <span className="tabular-nums">
                      {fmtNum(m.passengers)} pax
                    </span>
                  )}
                  {showRev && (
                    <span className="tabular-nums">{fmtRpFull(m.revenue)}</span>
                  )}
                </li>
              ))}
            </ul>
          </div>
        </aside>
      </div>
    </AssetPortal>
  );
}
