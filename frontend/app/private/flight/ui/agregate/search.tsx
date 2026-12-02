"use client";

import { AssetLayoutScrolly } from "@/assets/layout";
import { AssetLoading } from "@/assets/loading";
import { HandleQueryReplace } from "@/lib/query";
import { AssetInput } from "@/assets/input";
import {
  CalendarArrowDown,
  CalendarArrowUp,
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
import { FormEvent } from "react";

// Setiap field punya query key sendiri (sebelumnya semua field memakai
// "user_search" dan berbagi 1 state, sehingga pencarian tidak berfungsi)
const searchFields = [
  "dot_start_agregate",
  "dot_end_agregate",
  "airline_agregate",
  "flight_number_agregate",
  "departure_agregate",
  "route_agregate",
] as const;

// Dipakai juga oleh halaman Cargo (query key sama, target download beda)
export default function SearchAgregates({
  querys,
  canDownload,
  downloadTarget = "flight-agregates",
  downloadParams,
}: {
  querys: Pick<queryFlightType, (typeof searchFields)[number]>;
  canDownload?: boolean;
  downloadTarget?: string;
  // Ganti parameter download (mis. tanggal default per flight number)
  downloadParams?: Record<string, string>;
}) {
  const [queryReplace, wait] = HandleQueryReplace();

  // Submit semua field sekaligus dan kembali ke halaman 1
  const funcSearch = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    const params: Record<string, string | null> = { page: null };
    searchFields.forEach((key) => {
      params[key] = String(form.get(key) ?? "").trim() || null;
    });
    queryReplace(params);
  };
  const functReset = () => {
    const params: Record<string, string | null> = { page: null };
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
            queryKey="dot_start_agregate"
            titleInput="Date of travel start"
            typeData="date"
            queryVal={querys.dot_start_agregate}
          >
            <CalendarArrowDown className="text-slate-400" />
          </AssetInput>
          <div className="mx-1 h-6 w-1 rotate-12 rounded-full bg-slate-400" />
          <AssetInput
            className="h-8 w-36 md:w-40"
            queryKey="dot_end_agregate"
            titleInput="Date of travel end"
            typeData="date"
            queryVal={querys.dot_end_agregate}
          >
            <CalendarArrowUp className="text-slate-400" />
          </AssetInput>
        </div>
        <AssetInput
          className="h-8 w-36 md:w-40"
          queryKey="airline_agregate"
          titleInput="Airline (e.g JT)"
          typeData="text"
          queryVal={querys.airline_agregate}
          actionInput={(s) => s.toUpperCase()}
        >
          <Plane className="text-slate-400" />
        </AssetInput>
        <AssetInput
          className="h-8 w-36 md:w-40"
          queryKey="flight_number_agregate"
          titleInput="Flight number"
          typeData="text"
          queryVal={querys.flight_number_agregate}
          actionInput={(s) => s.toUpperCase()}
        >
          <PlaneLanding className="text-slate-400" />
        </AssetInput>
        <AssetInput
          className="h-8 w-36 md:w-40"
          queryKey="departure_agregate"
          titleInput="Departure (e.g CGK)"
          typeData="text"
          queryVal={querys.departure_agregate}
          actionInput={(s) => s.toUpperCase()}
        >
          <PlaneTakeoff className="text-slate-400" />
        </AssetInput>
        <AssetInput
          className="h-8 w-36 md:w-40"
          queryKey="route_agregate"
          titleInput="Route (e.g CGK-DPS)"
          typeData="text"
          queryVal={querys.route_agregate}
          actionInput={(s) => s.toUpperCase()}
        >
          <Route className="text-slate-400" />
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
          {canDownload && (
            <AssetDownload
              target={downloadTarget}
              params={
                downloadParams ?? {
                  date_start: querys.dot_start_agregate,
                  date_end: querys.dot_end_agregate,
                  airline: querys.airline_agregate,
                  flight_number: querys.flight_number_agregate,
                  departure: querys.departure_agregate,
                  route: querys.route_agregate,
                }
              }
            />
          )}
        </div>
      </form>
    </AssetLayoutScrolly>
  );
}
