import { backendFetch, backendQuery } from "@/lib/backend";
import { getAccessToken } from "@/lib/session";
import {
  ALL_ROUTES,
  agregatesType,
  detailFormatsType,
  detailsType,
  FlightReportType,
  initialsType,
  InsightType,
  queryFlightType,
} from "../models/model";
import { LibFormatNumberToDate } from "@/lib/format";

// Get list Initials
export async function ListInitial() {
  const token = await getAccessToken();
  const nullApps: initialsType = {
    airlines: [],
    regions: [],
    dates: [],
  };
  const res = await backendFetch<any>(`/icda/v1/flight/initials`, {
    accessToken: token,
  });
  if (!res.ok) return nullApps;
  return res.data as initialsType;
}

// Get list Agregates
export async function ListAgregates(querys: queryFlightType) {
  const token = await getAccessToken();
  const nullApps: LibRespage<agregatesType[]> = { data: [], total: 0 };
  const query = backendQuery({
    page: querys.page || 1,
    limit: querys.limit || 10,
    date_start: querys.dot_start_agregate,
    date_end: querys.dot_end_agregate,
    airline: querys.airline_agregate,
    flight_number: querys.flight_number_agregate,
    departure: querys.departure_agregate,
    route: querys.route_agregate,
  });
  const res = await backendFetch<any>(`/icda/v1/flight/agregates${query}`, {
    accessToken: token,
  });
  if (!res.ok) return nullApps;
  return res.data.agregates as LibRespage<agregatesType[]>;
}

// Get group insight
export async function GroupInsight(
  querys: queryFlightType,
  initialData: initialsType,
) {
  const token = await getAccessToken();
  const nullApps: InsightType = {
    card_kpi: {
      rph: 0,
      rphprv: 0,
      rpp: 0,
      rppprv: 0,
      pax: 0,
      paxprv: 0,
      lf: 0,
      lfprv: 0,
      flh: 0,
      flhprv: 0,
      cph: 0,
      cphprv: 0,
      profit: 0,
      profitprv: 0,
      profit_prstnc: 0,
      profit_prstncprv: 0,
      flight: 0,
      flightprv: 0,
      date: 0,
    },
    trend_revph: [],
    top_bottom: [],
    time_bucket: [],
  };
  const lastDate = initialData.dates[initialData.dates.length - 1];
  const latestDot =
    querys.insight_dot || (lastDate ? LibFormatNumberToDate(lastDate) : "");
  const query = backendQuery({
    date_operating: latestDot,
    airline: querys.airline_insight || initialData.airlines[0],
    region: querys.region_insight || initialData.regions[0],
    route: querys.route_insight === ALL_ROUTES ? "" : querys.route_insight,
    topbot: querys.topbot_rank,
    topbot_period: querys.topbot_period || "monthly",
    topbot_value: querys.topbot_value || "score",
    trend_period: querys.trend_period,
  });
  const res = await backendFetch<any>(`/icda/v1/flight/insight${query}`, {
    accessToken: token,
  });
  if (!res.ok) return nullApps;

  // Backend tidak mengirim field kpi bernilai 0 (omitempty), lengkapi dengan default
  const data = res.data as InsightType;
  return {
    ...nullApps,
    ...data,
    card_kpi: { ...nullApps.card_kpi, ...data.card_kpi },
  } as InsightType;
}

// Filter Flight list yang dipakai juga oleh tampilan per flight number.
// Tanpa tanggal: 31 hari sampai tanggal data terakhir (default backend).
export function reportParams(
  querys: queryFlightType,
  initialData: initialsType,
) {
  const lastDate = initialData.dates[initialData.dates.length - 1];
  return {
    date_start: querys.dot_start_agregate,
    date_end:
      querys.dot_end_agregate ||
      (!querys.dot_start_agregate && lastDate
        ? LibFormatNumberToDate(lastDate)
        : ""),
    airline: querys.airline_agregate,
    flight_number: querys.flight_number_agregate,
    departure: querys.departure_agregate,
    route: querys.route_agregate,
  };
}

// Flight list per flight number (flight number join + kargo)
export async function ListReport(
  querys: queryFlightType,
  initialData: initialsType,
): Promise<{ data: FlightReportType | null; error?: string }> {
  const token = await getAccessToken();
  const query = backendQuery(reportParams(querys, initialData));
  const res = await backendFetch<FlightReportType & { error?: string }>(
    `/icda/v1/flight/report${query}`,
    { accessToken: token },
  );
  if (!res.ok)
    return { data: null, error: res.data?.error ?? "Server not available" };
  return { data: res.data };
}

// "2026-09-17" <- 260917
function yymmddToIso(value: number) {
  const s = String(value).padStart(6, "0");
  return `20${s.slice(0, 2)}-${s.slice(2, 4)}-${s.slice(4, 6)}`;
}

// Format detail yang boleh dipakai user + rentang tanggal data (min/max input)
export async function ListDetailFormats() {
  const token = await getAccessToken();
  const nullApps: detailFormatsType = {
    formats: [],
    first_date: 0,
    last_date: 0,
  };
  const res = await backendFetch<detailFormatsType>(
    `/icda/v1/flight/detail-formats`,
    { accessToken: token },
  );
  if (!res.ok) return nullApps;
  return { ...nullApps, ...res.data };
}

// Data detail penumpang sesuai format terpilih
export async function ListDetails(
  querys: queryFlightType,
  options: detailFormatsType,
): Promise<detailsType & { error?: string; date: string }> {
  const format =
    options.formats.find((f) => f.key === querys.detail_format) ??
    options.formats[0];
  const date =
    querys.dot_start_detail ||
    (options.last_date ? yymmddToIso(options.last_date) : "");
  const nullApps = {
    format: format ?? { key: "", title: "", sub: "" },
    columns: [],
    details: { data: [], total: 0 },
    date,
  };
  if (!format || !date) return nullApps;

  const token = await getAccessToken();
  const query = backendQuery({
    format: format.key,
    page: querys.page_detail || 1,
    limit: 20,
    date_start: date,
    date_end: querys.dot_end_detail || date,
    airline: querys.airline_detail,
    flight_number: querys.flight_number_detail,
    departure: querys.departure_detail,
    route: querys.route_detail,
    search: querys.search_detail,
  });
  const res = await backendFetch<detailsType & { error?: string }>(
    `/icda/v1/flight/details${query}`,
    { accessToken: token },
  );
  if (!res.ok)
    return { ...nullApps, error: res.data?.error ?? "Server not available" };
  return { ...res.data, date };
}
