"use client";

import { AssetLayoutBar } from "@/assets/layout";
import { AssetInput } from "@/assets/input";
import {
  CalendarArrowDown,
  CalendarArrowUp,
  ContactRound,
  Plane,
  PlaneLanding,
  PlaneTakeoff,
  Route,
  SearchCode,
  SearchX,
} from "lucide-react";
import { AssetDownload } from "@/assets/download";
import {
  DetailQuery,
  detailPageParams,
  queryFlightType,
} from "../../models/model";
import { FormEvent, useState } from "react";
import { LibFormatNumberToDate } from "@/lib/format";

// Rentang tanggal maksimal (sama dengan detailMaxDays di backend)
const MAX_DAYS = 31;
const DAY_MS = 86_400_000;

// Tanggal ISO "YYYY-MM-DD" bisa dibandingkan langsung sebagai string
const shiftIso = (iso: string, days: number) =>
  new Date(Date.parse(iso + "T00:00:00Z") + days * DAY_MS)
    .toISOString()
    .slice(0, 10);
const clampIso = (iso: string, min?: string, max?: string) =>
  min && iso < min ? min : max && iso > max ? max : iso;

// Query key khusus tabel detail supaya tidak bentrok dengan tabel flight
const searchFields = [
  "dot_start_detail",
  "dot_end_detail",
  "airline_detail",
  "flight_number_detail",
  "departure_detail",
  "route_detail",
  "search_detail",
] as const;

export default function SearchDetail({
  querys,
  date,
  rangeDate,
  downloadFormat,
  onQuery,
  actions,
}: {
  querys: DetailQuery;
  date: string; // tanggal default (data terakhir)
  rangeDate?: number[]; // [min, max] yymmdd, batas pilihan input tanggal
  downloadFormat?: string; // key format yang tampil; kosong = tidak boleh download
  onQuery: (params: Record<string, string | null>) => void; // muat ulang detail saja
  actions?: React.ReactNode; // tombol tambahan di samping Download (mis. Upload fixes)
}) {
  // Start & end saling menyesuaikan: start <= end dan selisih maksimal
  // MAX_DAYS hari (inklusif), tetap di dalam rentang data.
  const dataMin = rangeDate?.length ? LibFormatNumberToDate(rangeDate[0]) : "";
  const dataMax = rangeDate?.length
    ? LibFormatNumberToDate(rangeDate[rangeDate.length - 1])
    : "";
  const [start, startSet] = useState(querys.dot_start_detail || date);
  const [end, endSet] = useState(
    querys.dot_end_detail || querys.dot_start_detail || date,
  );
  const changeStart = (value: string) => {
    startSet(value);
    if (!value) return;
    const latest = clampIso(shiftIso(value, MAX_DAYS - 1), undefined, dataMax);
    endSet((prev) =>
      !prev || prev < value ? value : prev > latest ? latest : prev,
    );
  };
  const changeEnd = (value: string) => {
    endSet(value);
    if (!value) return;
    const earliest = clampIso(shiftIso(value, -(MAX_DAYS - 1)), dataMin);
    startSet((prev) =>
      !prev || prev > value ? value : prev < earliest ? earliest : prev,
    );
  };

  const funcSearch = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    const params: Record<string, string | null> = { page_detail: null };
    searchFields.forEach((key) => {
      params[key] = String(form.get(key) ?? "").trim() || null;
    });
    onQuery(params);
  };
  const functReset = () => {
    const params: Record<string, string | null> = { page_detail: null };
    searchFields.forEach((key) => (params[key] = null));
    onQuery(params);
  };

  // Isian pencarian: label = awalan di dalam kotak (standar toolbar)
  const field = (
    key: keyof DetailQuery & keyof queryFlightType,
    prefix: string,
    placeholder: string,
    icon: React.ReactNode,
    width = "w-48",
  ) => (
    <AssetInput
      className={width}
      queryKey={key}
      prefix={prefix}
      titleInput={placeholder}
      typeData="text"
      queryVal={querys[key] as string | undefined}
      actionInput={(v) => v.toUpperCase()}
    >
      {icon}
    </AssetInput>
  );

  return (
    <AssetLayoutBar>
      <form onSubmit={funcSearch} className="flex flex-col gap-2 p-1">
        <div className="flex flex-wrap items-center justify-center gap-2">
          <AssetInput
            className="w-48"
            queryKey="dot_start_detail"
            prefix="From"
            typeData="date"
            rangeDate={rangeDate}
            queryVal={start}
            action={(e) => changeStart(e.target.value)}
          >
            <CalendarArrowDown />
          </AssetInput>
          <AssetInput
            className="w-48"
            queryKey="dot_end_detail"
            prefix="To"
            typeData="date"
            rangeDate={rangeDate}
            queryVal={end}
            action={(e) => changeEnd(e.target.value)}
          >
            <CalendarArrowUp />
          </AssetInput>
          {field("airline_detail", "Airline", "JT", <Plane />, "w-36")}
          {field(
            "flight_number_detail",
            "Flight",
            "706",
            <PlaneLanding />,
            "w-36",
          )}
          {field("departure_detail", "Depart", "CGK", <PlaneTakeoff />, "w-40")}
          {field("route_detail", "Route", "CGK-DPS", <Route />, "w-44")}
          <AssetInput
            className="w-72"
            queryKey="search_detail"
            prefix="Find"
            titleInput="Ticket, PNR or passenger name"
            typeData="text"
            queryVal={querys.search_detail}
          >
            <ContactRound />
          </AssetInput>
        </div>
        <div className="flex flex-wrap items-center justify-center gap-2 border-t border-slate-200/70 pt-2">
          <button
            type="submit"
            className="inline-flex h-9 cursor-pointer items-center gap-1.5 rounded-lg bg-sky-800 px-3 text-xs font-semibold text-white duration-200 hover:bg-sky-700"
          >
            <SearchCode className="h-4 w-4" aria-hidden="true" />
            Search
          </button>
          <button
            type="button"
            onClick={() => functReset()}
            className="inline-flex h-9 cursor-pointer items-center gap-1.5 rounded-lg bg-white px-3 text-xs font-semibold text-slate-700 ring-1 ring-slate-200 duration-200 hover:bg-slate-50"
          >
            <SearchX className="h-4 w-4" aria-hidden="true" />
            Reset
          </button>
          {((downloadFormat && date) || actions) && (
            <span
              className="mx-1 hidden h-6 w-px bg-slate-300 sm:block"
              aria-hidden="true"
            />
          )}
          {downloadFormat && date && (
            <AssetDownload
              target="flight-details"
              params={{
                format: downloadFormat,
                date_start: date,
                date_end: querys.dot_end_detail || date,
                airline: querys.airline_detail,
                flight_number: querys.flight_number_detail,
                departure: querys.departure_detail,
                route: querys.route_detail,
                search: querys.search_detail,
                ...detailPageParams(querys),
              }}
            />
          )}
          {actions}
        </div>
        {/* Filter bar halaman (airline / region / origin) ikut berlaku */}
        {(querys.al || querys.rg || querys.og) && (
          <p className="text-center text-[0.6875rem] text-slate-500">
            Also filtered by the bar above:{" "}
            {[
              querys.al && `Airline ${querys.al.split(",").join(", ")}`,
              querys.rg && `Region ${querys.rg.split(",").join(", ")}`,
              querys.og && `Origin ${querys.og.split(",").join(", ")}`,
            ]
              .filter(Boolean)
              .join(" · ")}
          </p>
        )}
      </form>
    </AssetLayoutBar>
  );
}
