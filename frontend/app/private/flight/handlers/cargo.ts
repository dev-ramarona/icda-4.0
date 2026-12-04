import { apiGet } from "@/lib/api";
import { backendQuery } from "@/lib/backend";
import {
  CargoInsight,
  RevenueAggregates,
  RevenueOptions,
  RevenueQuery,
} from "../models/revenue";
import { dateToIso, spanRange } from "../ui/revenue/lib";
import { pageFilters } from "./revenue";

// Halaman Cargo: filter & bentuk respons sama dengan Revenue

// Pilihan filter + tanggal kargo pertama/terakhir
export function GetCargoOptions() {
  return apiGet<RevenueOptions>("/icda/v1/flight/cargo-options");
}

export function GetCargoInsight(query: RevenueQuery, date: Date) {
  const q = backendQuery({ date: dateToIso(date), ...pageFilters(query) });
  return apiGet<CargoInsight>(`/icda/v1/flight/cargo-insight${q}`);
}

// Parameter Aggregates kargo (tabel & download memakai yang sama)
export function cargoAggregateParams(query: RevenueQuery, date: Date) {
  const [from, to] = spanRange(date, query.sp ?? "day");
  return {
    from: dateToIso(from),
    to: dateToIso(to),
    ...pageFilters(query),
    route: query.rt,
    q: query.q,
    group: query.gb,
    sort: query.so,
    dir: query.dr,
  };
}

export function GetCargoAggregates(query: RevenueQuery, date: Date) {
  const q = backendQuery({
    ...cargoAggregateParams(query, date),
    page: query.pg || 1,
    limit: query.limit || 20,
  });
  return apiGet<RevenueAggregates>(`/icda/v1/flight/cargo-aggregates${q}`);
}
