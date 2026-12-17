import { apiGet } from "@/lib/api";
import { backendQuery } from "@/lib/backend";
import {
  RevenueAggregates,
  RevenueInsight,
  RevenueOptions,
  RevenueQuery,
} from "../models/revenue";
import { dateToIso, isoToDate, spanRange, ymdToDate } from "../ui/revenue/lib";

// Pilihan filter + tanggal data pertama/terakhir
export function GetRevenueOptions() {
  return apiGet<RevenueOptions>("/icda/v1/flight/revenue-options");
}

// Tanggal aktif: dari URL kalau valid (di dalam min..max), kalau tidak
// tanggal terakhir yang data Join Flight-nya sudah masuk (options.ready)
export function activeDate(query: RevenueQuery, options: RevenueOptions): Date {
  const min = ymdToDate(options.min);
  const max = ymdToDate(options.max);
  const d = isoToDate(query.d ?? "");
  if (!d || d < min || d > max)
    return options.ready && options.ready >= options.min
      ? ymdToDate(Math.min(options.ready, options.max))
      : max;
  return d;
}

// Tanggal setelah data join terakhir: flight join masih dihitung terpisah
export function joinPending(date: Date, options: RevenueOptions) {
  return !!options.ready && date > ymdToDate(options.ready);
}

// Filter halaman (dipakai insight & aggregates)
export function pageFilters(query: RevenueQuery) {
  return { airline: query.al, region: query.rg, departure: query.og };
}

export function GetRevenueInsight(query: RevenueQuery, date: Date) {
  const q = backendQuery({ date: dateToIso(date), ...pageFilters(query) });
  return apiGet<RevenueInsight>(`/icda/v1/flight/revenue-insight${q}`);
}

// Parameter Aggregates (tabel & download memakai yang sama)
export function aggregateParams(query: RevenueQuery, date: Date) {
  const [from, to] = spanRange(date, query.sp ?? "day");
  return {
    from: dateToIso(from),
    to: dateToIso(to),
    ...pageFilters(query),
    route: query.rt,
    q: query.q,
    status: query.st,
    group: query.gb,
    sort: query.so,
    dir: query.dr,
    // Download per flight marketing (pivot) hanya untuk grup Flight
    view: !query.gb && query.vw === "mk" ? "marketing" : undefined,
  };
}

export function GetRevenueAggregates(query: RevenueQuery, date: Date) {
  const q = backendQuery({
    ...aggregateParams(query, date),
    page: query.pg || 1,
    limit: query.limit || 20,
  });
  return apiGet<RevenueAggregates>(`/icda/v1/flight/revenue-aggregates${q}`);
}
