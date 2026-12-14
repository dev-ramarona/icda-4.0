"use client";

// Aggregates Cargo: tabel per segmen penerbangan atau dikelompokkan, dengan
// filter halaman yang sama. Kolom tetap (bukan dari format role). Gaya
// tabel & toolbar sama dengan Aggregates Revenue.

import { ArrowDown, ArrowUp, ArrowUpDown, Layers } from "lucide-react";
import { AssetDownload } from "@/assets/download";
import AssetPagination from "@/assets/pagination";
import {
  AggColumn,
  AggRow,
  RevenueAggregates,
  RevenueQuery,
} from "../../models/revenue";
import { formatValue } from "../revenue/aggregates";
import { AssetFilterSelect, TOOLBAR_H } from "@/assets/select";
import { AssetToolbar } from "@/assets/toolbar";
import { AssetDataTable } from "@/assets/table";
import { ErrorBox } from "../revenue/error";
import {
  airlineName,
  fmtDayLong,
  fmtNum,
  regionName,
  ymdToDate,
  ymdToIso,
} from "../revenue/lib";
import { useRevenueNav } from "../revenue/nav";
import { AssetSegment } from "@/assets/panel";

const GROUPS: { key: string; label: string; unit: string }[] = [
  { key: "", label: "Flight", unit: "flight legs" },
  { key: "number", label: "Flight no.", unit: "flight numbers" },
  { key: "route", label: "Route", unit: "routes" },
  { key: "airline", label: "Airline", unit: "airlines" },
  { key: "region", label: "Region", unit: "regions" },
  { key: "aircraft", label: "Aircraft", unit: "aircraft types" },
  { key: "date", label: "Date", unit: "dates" },
];
const GROUP_FIELD: Record<string, string> = {
  number: "flight_number_operating",
  route: "route_operating",
  airline: "airline_operating",
  region: "region",
  aircraft: "aircraft_type",
  date: "date_operating",
};
// Identitas flight sudah ada di kolom pertama
const FLIGHT_ID = ["airline_operating", "flight_number_operating"];
// Ringkasan semua halaman
const TOTALS: [string, string][] = [
  ["flights", "Flights with cargo"],
  ["total_chargeable_weight", "Chargeable weight"],
  ["cargo_revenue", "Cargo revenue"],
  ["revenue_perkg", "Yield / kg"],
  ["weight_perflight", "Kg / flight"],
];
const TOTAL_TYPE: Record<string, AggColumn["type"]> = {
  flights: "number",
  total_chargeable_weight: "decimal",
  cargo_revenue: "money",
  revenue_perkg: "money",
  weight_perflight: "decimal",
};

export default function CargoAggregates({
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
  const group = query.gb ?? "";
  const span = query.sp ?? "day";
  const routes = query.rt ? query.rt.split(",") : [];

  return (
    <div className="flex flex-col gap-3">
      <AssetToolbar
        search={{
          value: query.q ?? "",
          placeholder: "Search ID-6231 or UPG-CGK",
          onSearch: (v) => go({ q: v, pg: null }),
        }}
        chips={
          routes.length > 0
            ? [
                {
                  key: "route",
                  label: `Route ${routes.join(" and ")}`,
                  onRemove: () => go({ rt: null, pg: null }),
                },
              ]
            : undefined
        }
        actions={
          canDownload &&
          data && (
            <AssetDownload target="flight-cargo" params={downloadParams} />
          )
        }
      >
        <AssetSegment
          label="Range"
          showLabel
          value={span}
          options={[
            ["day", "Day"],
            ["week", "Week"],
            ["month", "Month"],
          ]}
          onChange={(v) => go({ sp: v === "day" ? null : v, pg: null })}
        />
        <AssetFilterSelect
          label="Group by"
          icon={<Layers />}
          value={group}
          options={GROUPS.map((g) => [g.key, g.label])}
          onChange={(v) => go({ gb: v, pg: null, so: null, dr: null })}
        />
        {data && (
          <div className="flex items-center gap-1">
            <AssetFilterSelect
              label="Sort by"
              icon={<ArrowUpDown />}
              value={data.sort}
              options={data.columns.map((c) => [c.key, c.title])}
              onChange={(v) => go({ so: v, pg: null })}
            />
            <button
              type="button"
              onClick={() =>
                go({ dr: data.dir === "asc" ? "desc" : "asc", pg: null })
              }
              className={`flex ${TOOLBAR_H} w-9 cursor-pointer items-center justify-center rounded-lg bg-white text-slate-600 ring-1 ring-slate-200 hover:bg-slate-50`}
              aria-label={
                data.dir === "asc"
                  ? "Sorted ascending, switch to descending"
                  : "Sorted descending, switch to ascending"
              }
              title={data.dir === "asc" ? "Ascending" : "Descending"}
            >
              {data.dir === "asc" ? (
                <ArrowUp className="h-4 w-4" />
              ) : (
                <ArrowDown className="h-4 w-4" />
              )}
            </button>
          </div>
        )}
      </AssetToolbar>

      {error && <ErrorBox message={error} />}
      {data && <Body data={data} group={group} />}
    </div>
  );
}

function Body({ data, group }: { data: RevenueAggregates; group: string }) {
  const { go } = useRevenueNav();
  const groupField = GROUP_FIELD[group];
  const cols = data.columns.filter(
    (c) => !(group === "" && FLIGHT_ID.includes(c.key)) && c.key !== groupField,
  );
  const unit = GROUPS.find((g) => g.key === group)?.unit ?? "rows";

  const firstLabel = (r: AggRow) => {
    if (group === "")
      return `${r.airline_operating}-${r.flight_number_operating}`;
    const v = r[groupField];
    if (group === "airline") return airlineName(String(v));
    if (group === "region") return regionName(v);
    if (group === "date") return fmtDayLong(ymdToDate(Number(v)));
    return v ? String(v) : "No data";
  };
  // Klik baris grup: drill-down ke filter itu (aircraft tidak)
  const reset = { pg: null, so: null, dr: null, gb: null };
  const open = (r: AggRow) => {
    const v = r[groupField];
    if (!v) return;
    if (group === "route") return go({ ...reset, rt: String(v) });
    if (group === "airline") return go({ ...reset, al: String(v) });
    if (group === "region") return go({ ...reset, rg: String(v) });
    if (group === "date")
      return go({ ...reset, d: ymdToIso(Number(v)), sp: null });
    if (group === "number")
      return go({ ...reset, q: String(v).replace(" ", "-") });
  };
  const clickable = group !== "" && group !== "aircraft";
  const sortBy = (k: string) =>
    go({
      so: k,
      dr: data.sort === k && data.dir === "desc" ? "asc" : "desc",
      pg: null,
    });
  const cell = (r: AggRow, c: AggColumn) => (
    <span className="font-medium whitespace-nowrap text-slate-700 tabular-nums">
      {formatValue(c, r[c.key])}
    </span>
  );
  const right = (c: AggColumn) => !["text", "status"].includes(c.type);

  return (
    <div className="flex flex-col gap-3">
      <div>
        <div className="pb-2 text-center text-sm text-slate-500">
          Totals of all pages, excluding charter
        </div>
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
          {TOTALS.map(([k, title]) => (
            <div
              key={k}
              className="min-w-0 rounded-xl bg-slate-100 p-3 ring ring-white"
            >
              <div className="truncate text-sm font-semibold text-slate-600">
                {title}
              </div>
              <div className="truncate text-xl font-semibold tracking-tight text-slate-900 tabular-nums">
                {formatValue(
                  { key: k, title, type: TOTAL_TYPE[k] },
                  data.total[k],
                )}
                {TOTAL_TYPE[k] === "decimal" && data.total[k] != null && (
                  <span className="pl-1 text-sm font-medium text-slate-500">
                    kg
                  </span>
                )}
              </div>
            </div>
          ))}
        </div>
      </div>

      <AssetDataTable
        rows={data.rows}
        rowKey={(r, i) => String(r.id ?? i)}
        empty="No cargo matches this filter."
        first={{
          title: GROUPS.find((g) => g.key === group)?.label ?? "",
          render: firstLabel,
        }}
        columns={cols.map((c) => ({
          key: c.key,
          title: c.title,
          align: right(c) ? "right" : "left",
          render: (r: AggRow) => cell(r, c),
        }))}
        sort={{ key: data.sort, dir: data.dir, onSort: sortBy }}
        onRowClick={clickable ? open : undefined}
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
