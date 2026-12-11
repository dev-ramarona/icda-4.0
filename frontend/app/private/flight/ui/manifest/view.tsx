"use client";

// Manifest insight per kasus: tab (sesuai format role), filter tanggal /
// airline / origin, kartu angka, tren harian, sebaran, dan daftar flight
// (klik = penumpang flight itu). Tab selain Overview membaca summary per
// flight (mnfest_mnfsmr). Tanpa baseline. Angka "perlu dicek" merah kalau > 0.

import { AssetDownload } from "@/assets/download";
import AssetKpi from "@/assets/kpi";
import { AssetLayoutFix } from "@/assets/layout";
import { AssetBusy, AssetLoadingMini } from "@/assets/loading";
import { AssetPanel, AssetTabbedList } from "@/assets/panel";
import { AssetDataTable } from "@/assets/table";
import { GRADIENT, SERIES } from "@/lib/kpi";
import { HandleQueryReplace } from "@/lib/query";
import { X } from "lucide-react";
import { useEffect, useRef, useState, useTransition } from "react";
import {
  Bar,
  CartesianGrid,
  ComposedChart,
  Line,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { ActionManifestFlight } from "../../handlers/manifest-action";
import {
  ManifestFlight,
  ManifestInsight,
  ManifestKpi,
  ManifestQuery,
  ManifestTab,
} from "../../models/manifest";
import { CheckSection } from "./check";
import { ChartGradients, ChartTooltip } from "../revenue/parts";
import {
  fmtDate,
  fmtDayMonth,
  isoToDate,
  mondayOf,
  ymdToDate,
} from "../revenue/lib";
import FlightFilterBar from "../filter/filterbar";
import { fmtPeriod, periodsFor } from "./period";

const nf = (digits = 0) =>
  new Intl.NumberFormat("en-US", { maximumFractionDigits: digits });

// Format angka menurut satuan KPI
function fmtUnit(unit: ManifestKpi["unit"] | string, v: number): string {
  switch (unit) {
    case "percent":
      return `${nf(1).format(v)}%`;
    case "kg":
      return `${nf().format(v)} kg`;
    case "rate":
      return nf(2).format(v);
    case "hours":
      return `${nf().format(v)} hrs`;
    case "number":
      return nf(1).format(v);
    default:
      return nf().format(v);
  }
}

// Tab dengan "perlu dicek" yang satuannya sama dengan nilai tren:
// batang bertumpuk. Selain itu (Overview, Baggage) garis merah sumbu kanan.
const STACKED = [
  "TICKET",
  "INFANT",
  "PAPER",
  "SEATASSIGN",
  "WCHR",
  "IR",
  "CREW",
  "JEDDAH",
  "DATACHECK",
];

// YYMMDDhhmm -> "09 Dec 2026 14:47"
function fmtStamp(v?: number) {
  const s = String(v ?? "");
  if (!/^\d{10}$/.test(s)) return "";
  return `${fmtDate(ymdToDate(Number(s.slice(0, 6))))} ${s.slice(6, 8)}:${s.slice(8, 10)}`;
}

export default function ManifestView({
  tabs,
  query,
  data,
  error,
  firstDate,
  lastDate,
  airlines,
  departures,
  canDownload,
  canReview,
  canSubmit,
}: {
  tabs: ManifestTab[];
  query: Required<ManifestQuery>;
  data: ManifestInsight | null;
  error?: string;
  firstDate: number;
  lastDate: number;
  airlines: string[];
  departures: string[];
  canDownload: boolean;
  canReview: boolean; // admin manifest: isi kolom admin, Clear / Not clear
  canSubmit: boolean; // staff station: settlement + bukti
}) {
  const [replace, waiting] = HandleQueryReplace();
  // Tab yang sedang dibuka (sebelum data baru datang): tombolnya langsung
  // aktif, isi lama diredupkan + loader, jadi user tahu sedang memuat.
  const [nextTab, nextTabSet] = useState("");
  const shownTab = waiting && nextTab ? nextTab : query.tab;
  const openTab = (key: string) => {
    if (key === shownTab) return;
    nextTabSet(key);
    // Tanggal & periode tetap; periode yang tidak ada di tab baru (All di
    // Overview) kembali ke default tab itu di server
    replace({ tab: key });
  };
  const start = isoToDate(query.ds);
  const end = isoToDate(query.de);

  return (
    <div className="flex flex-col gap-3 pb-3">
      {/* Tab kasus */}
      {tabs.length > 1 && (
        <nav
          className="mx-3 flex flex-wrap justify-center gap-0.5 self-center rounded-lg bg-white p-0.5 ring-1 ring-slate-200"
          aria-label="Manifest cases"
        >
          {tabs.map((t) => (
            <button
              key={t.key}
              type="button"
              onClick={() => openTab(t.key)}
              aria-current={t.key === shownTab ? "page" : undefined}
              className={`cursor-pointer rounded-md px-3 py-1.5 text-xs font-semibold whitespace-nowrap duration-200 focus-visible:ring-2 focus-visible:ring-sky-500 focus-visible:outline-none ${
                t.key === shownTab
                  ? "bg-sky-800 text-white"
                  : "text-slate-600 hover:bg-slate-100"
              }`}
            >
              {t.title}
            </button>
          ))}
        </nav>
      )}

      {/* Filter sama dengan Revenue (tanpa region) + periode */}
      <FlightFilterBar
        key={`${query.tab}|${query.d}|${query.pd}|${query.al}|${query.og}`}
        options={{ airlines, departures, min: firstDate, max: lastDate }}
        date={query.d}
        airline={query.al}
        origin={query.og}
        period={query.pd}
        periods={periodsFor(query.tab)}
        rangeLabel={start && end ? fmtPeriod(start, end) : undefined}
        pending={waiting}
        onApply={(p) => replace({ ...p, rg: null, ds: null, de: null })}
      />

      <AssetBusy busy={waiting} className="flex flex-col gap-3 px-3">
        {error || !data ? (
          <div className="flex h-40 items-center justify-center rounded-xl bg-slate-100 text-slate-500 ring ring-white">
            {error ?? "Manifest insight not available"}
          </div>
        ) : (
          <Insight
            data={data}
            query={query}
            canDownload={canDownload}
            canReview={canReview}
            canSubmit={canSubmit}
            onFilter={(p) => replace(p)}
          />
        )}
      </AssetBusy>
    </div>
  );
}

// ------------------------------------------------------------
// Isi insight
// ------------------------------------------------------------

function Insight({
  data,
  query,
  canDownload,
  canReview,
  canSubmit,
  onFilter,
}: {
  data: ManifestInsight;
  query: Required<ManifestQuery>;
  canDownload: boolean;
  canReview: boolean;
  canSubmit: boolean;
  onFilter: (p: Record<string, string | null>) => void;
}) {
  const period = `${fmtDate(ymdToDate(data.from))} – ${fmtDate(ymdToDate(data.to))}`;
  const half = Math.ceil(data.breakdowns.length / 2);
  // Klik departure / airline = filter halaman
  const select = (key: string) => (value: string) => {
    if (value === "-") return;
    if (key === "departure") onFilter({ og: value });
    if (key === "airline") onFilter({ al: value });
  };
  const tabbed = (list: typeof data.breakdowns, title: string) =>
    list.length > 0 && (
      <AssetTabbedList
        title={title}
        note="Largest first. Red: has cases that need checking. Click an airport or airline to filter"
        tabs={list.map((b) => ({
          key: b.key,
          label: b.title,
          empty: "No data",
          onSelect: select(b.key),
          items: b.items.map((it) => ({
            key: it.key,
            label: it.label,
            value: it.value,
            valueText: fmtUnit(b.unit, it.value),
            detail: it.detail,
            loss: it.flag,
          })),
        }))}
      />
    );

  return (
    <>
      <p className="text-center text-xs text-slate-500">
        {period}
        {data.updated ? ` · Data as of ${fmtStamp(data.updated)}` : ""}
      </p>
      {!!data.missing?.length && (
        <div
          role="status"
          className="rounded-xl bg-amber-50 p-3 text-sm text-amber-800 ring-1 ring-amber-200"
        >
          Summary not built yet for {data.missing.length} of{" "}
          {data.trend.points.length} days (
          {data.missing
            .slice(0, 5)
            .map((d) => fmtDayMonth(ymdToDate(d)))
            .join(", ")}
          {data.missing.length > 5 ? ", …" : ""}). Numbers for those days are
          empty. Rebuild them in Process › Passenger list › Manifest summary.
        </div>
      )}

      {/* Kartu angka */}
      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
        {data.kpis.map((k) => (
          <AssetLayoutFix key={k.key}>
            <AssetKpi
              label={k.label}
              value={k.value}
              format={(v) => fmtUnit(k.unit, v)}
              hint={k.hint}
              loss={k.flag && k.value > 0}
              status={k.flag ? (k.value > 0 ? "critical" : "good") : undefined}
              statusLabel={
                k.flag ? (k.value > 0 ? "Check" : "None") : undefined
              }
            />
          </AssetLayoutFix>
        ))}
      </div>

      {data.check && (
        <CheckSection
          check={data.check}
          query={query}
          canReview={canReview}
          canSubmit={canSubmit}
        />
      )}

      <Trend data={data} />

      <div className="grid grid-cols-1 gap-3 lg:grid-cols-2">
        {tabbed(data.breakdowns.slice(0, half), "Where it happens")}
        {tabbed(data.breakdowns.slice(half), "More breakdowns")}
      </div>

      <Cases
        key={`${data.tab}-${data.from}-${data.to}-${query.al}-${query.og}`}
        data={data}
        query={query}
        canDownload={canDownload}
      />
    </>
  );
}

// Lebih dari ini (hari) tren ditampilkan per minggu (Senin)
const WEEKLY_AFTER = 62;

// Tren harian: batang nilai; "perlu dicek" merah (bertumpuk atau garis)
function Trend({ data }: { data: ManifestInsight }) {
  const stacked = STACKED.includes(data.tab);
  const flagLabel = data.trend.flag_label;
  // Rentang panjang (mis. periode All): per minggu, supaya batang terbaca
  const weekly = data.trend.points.length > WEEKLY_AFTER;
  const buckets = new Map<string, { value: number; flagged: number }>();
  for (const p of data.trend.points) {
    const d = ymdToDate(p.date);
    const key = weekly ? `w ${fmtDate(mondayOf(d))}` : fmtDayMonth(d);
    const b = buckets.get(key) ?? { value: 0, flagged: 0 };
    b.value += p.value;
    b.flagged += p.flagged;
    buckets.set(key, b);
  }
  const points = [...buckets].map(([label, b]) => ({
    label,
    value: stacked ? b.value - b.flagged : b.value,
    flagged: b.flagged,
  }));
  const per = weekly ? "week" : "day";
  const hasFlag = !!flagLabel && points.some((p) => p.flagged > 0);
  const label = (key: string) =>
    key === "flagged"
      ? (flagLabel ?? "")
      : stacked && hasFlag
        ? `${data.trend.label} (no issue)`
        : data.trend.label;
  return (
    <AssetPanel
      title={weekly ? "Weekly trend" : "Daily trend"}
      note={
        hasFlag
          ? `${data.trend.label} per ${per}. Red: ${flagLabel?.toLowerCase()}`
          : `${data.trend.label} per ${per}`
      }
    >
      <div className="h-64 w-full">
        <ResponsiveContainer width="100%" height="100%">
          <ComposedChart
            data={points}
            margin={{ top: 8, right: 0, bottom: 0, left: 0 }}
          >
            <ChartGradients id="mf" />
            <CartesianGrid stroke={SERIES.grid} vertical={false} />
            <XAxis
              dataKey="label"
              tickLine={false}
              axisLine={false}
              tick={{ fill: SERIES.axis, fontSize: 10 }}
              minTickGap={8}
            />
            <YAxis
              yAxisId="left"
              width={56}
              tickLine={false}
              axisLine={false}
              tick={{ fill: SERIES.axis, fontSize: 10 }}
              tickFormatter={(v) => nf().format(v)}
              allowDecimals={false}
            />
            {hasFlag && !stacked && (
              <YAxis
                yAxisId="right"
                orientation="right"
                width={40}
                tickLine={false}
                axisLine={false}
                tick={{ fill: GRADIENT.lowStart, fontSize: 10 }}
                allowDecimals={false}
              />
            )}
            <Tooltip
              cursor={{ fill: "rgba(11,11,11,0.05)" }}
              content={(props) => (
                <ChartTooltip
                  {...props}
                  row={(v, key) => [label(key), nf().format(v ?? 0)]}
                />
              )}
            />
            <Bar
              yAxisId="left"
              dataKey="value"
              stackId={stacked ? "a" : undefined}
              fill="url(#mfHigh)"
              radius={stacked && hasFlag ? [0, 0, 0, 0] : [4, 4, 0, 0]}
              isAnimationActive={false}
            />
            {hasFlag && stacked && (
              <Bar
                yAxisId="left"
                dataKey="flagged"
                stackId="a"
                fill="url(#mfLow)"
                radius={[4, 4, 0, 0]}
                isAnimationActive={false}
              />
            )}
            {hasFlag && !stacked && (
              <Line
                yAxisId="right"
                dataKey="flagged"
                stroke={GRADIENT.lowStart}
                strokeWidth={2}
                dot={{ r: 3, fill: GRADIENT.lowStart, stroke: "white" }}
                isAnimationActive={false}
              />
            )}
          </ComposedChart>
        </ResponsiveContainer>
      </div>
    </AssetPanel>
  );
}

// Nilai sel tabel menurut jenis kolom
function cellText(row: Record<string, unknown>, key: string, kind: string) {
  const v = row[key];
  if (v === undefined || v === null || v === "") return "-";
  if (kind === "date") return fmtDate(ymdToDate(Number(v)));
  if (kind === "number") return nf(1).format(Number(v));
  return String(v);
}

function flagBadge(v: unknown) {
  return v ? (
    <span className="rounded-md bg-red-50 px-1.5 py-0.5 text-[0.625rem] font-semibold whitespace-nowrap text-red-800 ring-1 ring-red-200">
      {String(v)}
    </span>
  ) : (
    <span className="text-slate-400">-</span>
  );
}

function tableColumns(columns: ManifestInsight["cases"]["columns"]) {
  return columns.map((col) => ({
    key: col.key,
    title: col.label,
    align: col.kind === "number" ? ("right" as const) : undefined,
    render: (r: Record<string, unknown>) =>
      col.key === "flag" ? (
        flagBadge(r.flag)
      ) : (
        <span className="text-xs whitespace-nowrap">
          {cellText(r, col.key, col.kind)}
        </span>
      ),
  }));
}

// Daftar flight (tab summary) / kasus (Overview). Klik flight = daftar
// penumpangnya di bawah tabel. Bisa di-download.
function Cases({
  data,
  query,
  canDownload,
}: {
  data: ManifestInsight;
  query: Required<ManifestQuery>;
  canDownload: boolean;
}) {
  const c = data.cases;
  const byFlight = c.unit === "flight";
  const [open, openSet] = useState<Record<string, unknown> | null>(null);
  const openKey = open ? String(open.key) : "";
  return (
    <>
      <AssetPanel
        title={c.title}
        note={c.note}
        action={
          canDownload &&
          c.total > 0 && (
            <AssetDownload
              target="flight-manifest-cases"
              params={{
                tab: data.tab,
                date_start: query.ds,
                date_end: query.de,
                airline: query.al,
                departure: query.og,
              }}
            />
          )
        }
      >
        <AssetDataTable
          rows={c.rows}
          rowKey={(r, i) =>
            `${String(r.key ?? r.pnr ?? "")}-${String(r.flight ?? "")}-${i}`
          }
          onRowClick={
            byFlight
              ? (r) => openSet(String(r.key) === openKey ? null : r)
              : undefined
          }
          selected={byFlight ? (r) => String(r.key) === openKey : undefined}
          empty="No cases in this period."
          height="max-h-120"
          columns={tableColumns(c.columns)}
        />
      </AssetPanel>
      {open && (
        <FlightPassengers
          key={openKey}
          flightKey={openKey}
          label={`${String(open.flight ?? "")} ${String(open.route ?? "")}`}
          query={query}
          onClose={() => openSet(null)}
        />
      )}
    </>
  );
}

// Penumpang satu flight untuk kasus tab ini (dibaca langsung dari detail)
function FlightPassengers({
  flightKey,
  label,
  query,
  onClose,
}: {
  flightKey: string;
  label: string;
  query: Required<ManifestQuery>;
  onClose: () => void;
}) {
  const [res, resSet] = useState<{ data?: ManifestFlight; error?: string }>();
  const [loading, startLoading] = useTransition();
  const ref = useRef<HTMLDivElement>(null);
  const { tab, ds, de, al, og } = query;
  useEffect(() => {
    startLoading(async () => {
      resSet(await ActionManifestFlight({ tab, ds, de, al, og }, flightKey));
    });
  }, [flightKey, tab, ds, de, al, og]);
  useEffect(() => {
    ref.current?.scrollIntoView({ behavior: "smooth", block: "nearest" });
  }, [flightKey]);
  const f = res?.data;
  return (
    <div ref={ref} className="scroll-mt-24">
      <AssetPanel
        title={f?.title ?? `Passengers · ${label}`}
        note={
          loading
            ? "Loading passengers…"
            : (res?.error ?? f?.note ?? "Passengers on this flight")
        }
        action={
          <button
            type="button"
            onClick={onClose}
            aria-label="Close passenger list"
            className="flex h-8 cursor-pointer items-center gap-1 rounded-lg bg-white px-2.5 text-xs font-semibold text-slate-600 ring-1 ring-slate-200 duration-200 hover:bg-slate-50"
          >
            <X className="h-3.5 w-3.5" /> Close
          </button>
        }
      >
        <div className="relative min-h-40">
          <AssetLoadingMini show={loading} size="sm" />
          {res?.error ? (
            <div className="flex h-40 items-center justify-center text-red-700">
              {res.error}
            </div>
          ) : (
            f && (
              <AssetDataTable
                rows={f.rows}
                rowKey={(r, i) => `${String(r.pnr ?? "")}-${i}`}
                empty="No passengers for this case on this flight."
                height="max-h-120"
                columns={tableColumns(f.columns)}
              />
            )
          )}
        </div>
      </AssetPanel>
    </div>
  );
}
