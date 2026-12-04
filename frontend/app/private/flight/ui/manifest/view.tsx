"use client";

// Manifest insight per kasus: tab (sesuai format role), filter tanggal /
// airline / origin, kartu angka, tren harian, sebaran, dan daftar kasus.
// Tanpa baseline (fokus ke kasus). Angka "perlu dicek" merah kalau > 0.

import { AssetDownload } from "@/assets/download";
import AssetKpi from "@/assets/kpi";
import { AssetLayoutFix } from "@/assets/layout";
import { AssetLoading } from "@/assets/loading";
import { AssetPanel, AssetTabbedList } from "@/assets/panel";
import { AssetLinkSegment } from "@/assets/segmented";
import { AssetDataTable } from "@/assets/table";
import { GRADIENT, SERIES } from "@/lib/kpi";
import { HandleQueryReplace } from "@/lib/query";
import { CalendarDays, Plane, PlaneTakeoff } from "lucide-react";
import { useState } from "react";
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
import {
  ManifestInsight,
  ManifestKpi,
  ManifestQuery,
  ManifestTab,
} from "../../models/manifest";
import { ChartGradients, ChartTooltip } from "../revenue/parts";
import { fmtDate, fmtDayMonth, ymdToDate } from "../revenue/lib";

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
const STACKED = ["INFANT", "PAPER", "WCHR", "IR", "CREW", "DATACHECK"];

export default function ManifestView({
  tabs,
  query,
  data,
  error,
  firstDate,
  lastDate,
  canDownload,
}: {
  tabs: ManifestTab[];
  query: Required<ManifestQuery>;
  data: ManifestInsight | null;
  error?: string;
  firstDate: number;
  lastDate: number;
  canDownload: boolean;
}) {
  const [replace, waiting] = HandleQueryReplace();
  const tabHref = (key: string) => {
    const p = new URLSearchParams({ tab: key });
    if (query.al) p.set("al", query.al);
    if (query.og) p.set("og", query.og);
    return `/private/flight/manifest?${p}`;
  };

  return (
    <div className="flex flex-col gap-3 p-3">
      {/* Tab kasus */}
      {tabs.length > 1 && (
        <AssetLinkSegment
          ariaLabel="Manifest cases"
          active={query.tab}
          items={tabs.map((t) => ({
            key: t.key,
            label: t.title,
            href: tabHref(t.key),
          }))}
        />
      )}

      <Filters
        query={query}
        maxDays={tabs.find((t) => t.key === query.tab)?.max_days ?? 31}
        firstDate={firstDate}
        lastDate={lastDate}
        onChange={(p) => replace(p)}
      />

      <div
        className={`relative flex flex-col gap-3 duration-300 ${waiting ? "opacity-50" : ""}`}
      >
        <AssetLoading show={waiting} size="sm" />
        {error || !data ? (
          <div className="flex h-40 items-center justify-center rounded-xl bg-slate-100 text-slate-500 ring ring-white">
            {error ?? "Manifest insight not available"}
          </div>
        ) : (
          <Insight
            data={data}
            query={query}
            canDownload={canDownload}
            onFilter={(p) => replace(p)}
          />
        )}
      </div>
    </div>
  );
}

// ------------------------------------------------------------
// Filter: rentang tanggal, airline, origin
// ------------------------------------------------------------

function Filters({
  query,
  maxDays,
  firstDate,
  lastDate,
  onChange,
}: {
  query: Required<ManifestQuery>;
  maxDays: number;
  firstDate: number;
  lastDate: number;
  onChange: (p: Record<string, string | null>) => void;
}) {
  const iso = (v: number) =>
    v ? ymdToDate(v).toISOString().slice(0, 10) : undefined;
  return (
    <AssetLayoutFix className="h-fit w-full">
      <div className="flex flex-wrap items-end gap-3">
        <DateBox
          label="From"
          value={query.ds}
          min={iso(firstDate)}
          max={iso(lastDate)}
          onChange={(v) => onChange({ ds: v })}
        />
        <DateBox
          label="To"
          value={query.de}
          min={iso(firstDate)}
          max={iso(lastDate)}
          onChange={(v) => onChange({ de: v })}
        />
        <CodeBox
          label="Airline"
          placeholder="e.g JT,ID"
          value={query.al}
          icon={<Plane className="h-4 w-4" />}
          onApply={(v) => onChange({ al: v || null })}
        />
        <CodeBox
          label="Origin"
          placeholder="e.g CGK"
          value={query.og}
          icon={<PlaneTakeoff className="h-4 w-4" />}
          onApply={(v) => onChange({ og: v || null })}
        />
        <p className="pb-1.5 text-xs text-slate-500">
          Up to {maxDays} days. Data available until{" "}
          {lastDate ? fmtDate(ymdToDate(lastDate)) : "-"}.
        </p>
      </div>
    </AssetLayoutFix>
  );
}

function DateBox({
  label,
  value,
  min,
  max,
  onChange,
}: {
  label: string;
  value: string;
  min?: string;
  max?: string;
  onChange: (v: string) => void;
}) {
  return (
    <label className="flex flex-col gap-1 text-xs font-semibold text-slate-600">
      {label}
      <span className="flex h-8 items-center gap-2 rounded-lg bg-white px-2.5 ring ring-slate-200">
        <CalendarDays className="h-4 w-4 text-slate-400" aria-hidden="true" />
        <input
          type="date"
          className="cursor-pointer bg-transparent text-sm font-medium text-slate-800 outline-none"
          value={value}
          min={min}
          max={max}
          onChange={(e) => e.target.value && onChange(e.target.value)}
        />
      </span>
    </label>
  );
}

// Kode dipisah koma (huruf besar), diterapkan saat Enter / keluar kotak
function CodeBox({
  label,
  placeholder,
  value,
  icon,
  onApply,
}: {
  label: string;
  placeholder: string;
  value: string;
  icon: React.ReactNode;
  onApply: (v: string) => void;
}) {
  const [text, setText] = useState(value);
  const [synced, setSynced] = useState(value);
  if (value !== synced) {
    setSynced(value);
    setText(value);
  }
  const apply = () => {
    const clean = text
      .toUpperCase()
      .split(/[\s,]+/)
      .filter(Boolean)
      .join(",");
    if (clean !== value) onApply(clean);
  };
  return (
    <label className="flex flex-col gap-1 text-xs font-semibold text-slate-600">
      {label}
      <span className="flex h-8 w-36 items-center gap-2 rounded-lg bg-white px-2.5 text-slate-400 ring ring-slate-200">
        {icon}
        <input
          className="w-full min-w-0 bg-transparent text-sm font-medium text-slate-800 uppercase outline-none"
          value={text}
          placeholder={placeholder}
          onChange={(e) => setText(e.target.value)}
          onBlur={apply}
          onKeyDown={(e) => e.key === "Enter" && apply()}
        />
      </span>
    </label>
  );
}

// ------------------------------------------------------------
// Isi insight
// ------------------------------------------------------------

function Insight({
  data,
  query,
  canDownload,
  onFilter,
}: {
  data: ManifestInsight;
  query: Required<ManifestQuery>;
  canDownload: boolean;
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
      <p className="text-center text-xs text-slate-500">{period}</p>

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

      <Trend data={data} />

      <div className="grid grid-cols-1 gap-3 lg:grid-cols-2">
        {tabbed(data.breakdowns.slice(0, half), "Where it happens")}
        {tabbed(data.breakdowns.slice(half), "More breakdowns")}
      </div>

      <Cases data={data} query={query} canDownload={canDownload} />
    </>
  );
}

// Tren harian: batang nilai; "perlu dicek" merah (bertumpuk atau garis)
function Trend({ data }: { data: ManifestInsight }) {
  const stacked = STACKED.includes(data.tab);
  const flagLabel = data.trend.flag_label;
  const points = data.trend.points.map((p) => ({
    label: fmtDayMonth(ymdToDate(p.date)),
    value: stacked ? p.value - p.flagged : p.value,
    flagged: p.flagged,
  }));
  const hasFlag = !!flagLabel && points.some((p) => p.flagged > 0);
  const label = (key: string) =>
    key === "flagged"
      ? (flagLabel ?? "")
      : stacked && hasFlag
        ? `${data.trend.label} (no issue)`
        : data.trend.label;
  return (
    <AssetPanel
      title="Daily trend"
      note={
        hasFlag
          ? `${data.trend.label} per day. Red: ${flagLabel?.toLowerCase()}`
          : `${data.trend.label} per day`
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

// Daftar kasus (read-only): yang perlu dicek di atas, bisa di-download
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
  const cell = (row: Record<string, unknown>, key: string, kind: string) => {
    const v = row[key];
    if (v === undefined || v === null || v === "") return "-";
    if (kind === "date") return fmtDate(ymdToDate(Number(v)));
    if (kind === "number") return nf(1).format(Number(v));
    return String(v);
  };
  return (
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
          `${String(r.pnr ?? "")}-${String(r.flight ?? "")}-${i}`
        }
        empty="No cases in this period."
        height="max-h-120"
        columns={c.columns.map((col) => ({
          key: col.key,
          title: col.label,
          align: col.kind === "number" ? ("right" as const) : undefined,
          render: (r: Record<string, unknown>) =>
            col.key === "flag" ? (
              r.flag ? (
                <span className="rounded-md bg-red-50 px-1.5 py-0.5 text-[0.625rem] font-semibold whitespace-nowrap text-red-800 ring-1 ring-red-200">
                  {String(r.flag)}
                </span>
              ) : (
                <span className="text-slate-400">-</span>
              )
            ) : (
              <span className="text-xs whitespace-nowrap">
                {cell(r, col.key, col.kind)}
              </span>
            ),
        }))}
      />
    </AssetPanel>
  );
}
