"use client";

import { AssetLayoutScrolly } from "@/assets/layout";
import { AssetLoading } from "@/assets/loading";
import { HandleQueryReplace } from "@/lib/query";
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
import AssetButton from "@/assets/button";
import { AssetDownload } from "@/assets/download";
import { queryFlightType } from "../../models/model";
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
}: {
  querys: queryFlightType;
  date: string; // tanggal default (data terakhir)
  rangeDate?: number[]; // [min, max] yymmdd, batas pilihan input tanggal
  downloadFormat?: string; // key format yang tampil; kosong = tidak boleh download
}) {
  const [queryReplace, wait] = HandleQueryReplace();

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
    queryReplace(params);
  };
  const functReset = () => {
    const params: Record<string, string | null> = { page_detail: null };
    searchFields.forEach((key) => (params[key] = null));
    queryReplace(params);
  };

  return (
    <AssetLayoutScrolly className="h-fit p-1">
      <AssetLoading show={wait} size="sm" />
      <form
        onSubmit={funcSearch}
        className="flex flex-wrap items-center justify-center gap-x-3 gap-y-6 px-1 pt-6 pb-1"
      >
        <div className="flex items-center gap-1">
          <AssetInput
            className="h-8 w-36 md:w-40"
            queryKey="dot_start_detail"
            titleInput="Date flown start"
            typeData="date"
            rangeDate={rangeDate}
            queryVal={start}
            action={(e) => changeStart(e.target.value)}
          >
            <CalendarArrowDown className="text-slate-400" />
          </AssetInput>
          <div className="mx-1 h-6 w-1 rotate-12 rounded-full bg-slate-400" />
          <AssetInput
            className="h-8 w-36 md:w-40"
            queryKey="dot_end_detail"
            titleInput="Date flown end (max 31 days)"
            typeData="date"
            rangeDate={rangeDate}
            queryVal={end}
            action={(e) => changeEnd(e.target.value)}
          >
            <CalendarArrowUp className="text-slate-400" />
          </AssetInput>
        </div>
        <AssetInput
          className="h-8 w-36 md:w-40"
          queryKey="airline_detail"
          titleInput="Airline (e.g JT)"
          typeData="text"
          queryVal={querys.airline_detail}
          actionInput={(s) => s.toUpperCase()}
        >
          <Plane className="text-slate-400" />
        </AssetInput>
        <AssetInput
          className="h-8 w-36 md:w-40"
          queryKey="flight_number_detail"
          titleInput="Flight number"
          typeData="text"
          queryVal={querys.flight_number_detail}
          actionInput={(s) => s.toUpperCase()}
        >
          <PlaneLanding className="text-slate-400" />
        </AssetInput>
        <AssetInput
          className="h-8 w-36 md:w-40"
          queryKey="departure_detail"
          titleInput="Departure (e.g CGK)"
          typeData="text"
          queryVal={querys.departure_detail}
          actionInput={(s) => s.toUpperCase()}
        >
          <PlaneTakeoff className="text-slate-400" />
        </AssetInput>
        <AssetInput
          className="h-8 w-36 md:w-40"
          queryKey="route_detail"
          titleInput="Route (e.g CGK-DPS)"
          typeData="text"
          queryVal={querys.route_detail}
          actionInput={(s) => s.toUpperCase()}
        >
          <Route className="text-slate-400" />
        </AssetInput>
        <AssetInput
          className="h-8 w-48 md:w-56"
          queryKey="search_detail"
          titleInput="Ticket, PNR or passenger name"
          typeData="text"
          queryVal={querys.search_detail}
        >
          <ContactRound className="text-slate-400" />
        </AssetInput>
        <div className="flex w-full items-center justify-center gap-1 md:w-fit">
          <AssetButton
            className="h-8 w-10"
            color="dark"
            active="pasive"
            type="submit"
          >
            <SearchCode className="h-5 text-slate-100" strokeWidth="2.5" />
          </AssetButton>
          <AssetButton
            className="h-8 w-10"
            color="danger"
            active="pasive"
            type="button"
            action={() => functReset()}
          >
            <SearchX className="h-5 text-white" strokeWidth="2.5" />
          </AssetButton>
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
              }}
            />
          )}
        </div>
      </form>
    </AssetLayoutScrolly>
  );
}
