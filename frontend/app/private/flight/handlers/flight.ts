import { backendFetch, backendQuery } from "@/lib/backend";
import { getAccessToken } from "@/lib/session";
import {
  detailFormatsType,
  detailsType,
  DetailData,
  DetailQuery,
  detailPageParams,
} from "../models/model";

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
  querys: DetailQuery,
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
    ...detailPageParams(querys),
  });
  const res = await backendFetch<detailsType & { error?: string }>(
    `/icda/v1/flight/details${query}`,
    { accessToken: token },
  );
  if (!res.ok)
    return { ...nullApps, error: res.data?.error ?? "Server not available" };
  // Format dari daftar (/detail-formats) tetap dipakai: hanya daftar itu yang
  // membawa can_upload / description (respons /details tidak)
  return { ...res.data, format: { ...res.data.format, ...format }, date };
}

// Format (sesuai halaman Revenue / Manifest) + satu halaman data detail.
// Dipakai render server pertama (FetchDetail) dan server action saat user
// mengganti format, filter atau halaman detail. null = tidak ada format.
export async function LoadDetail(
  query: DetailQuery,
  sub?: "REVENUE" | "MANIFEST",
): Promise<DetailData | null> {
  const all = await ListDetailFormats();
  const options = sub
    ? { ...all, formats: all.formats.filter((f) => f.sub === sub) }
    : all;
  if (options.formats.length === 0) return null;
  const res = await ListDetails(query, options);
  return {
    formats: options.formats,
    format: res.format,
    columns: res.columns,
    rows: res.details.data,
    total: res.details.total,
    date: res.date,
    rangeDate:
      options.first_date && options.last_date
        ? [options.first_date, options.last_date]
        : undefined,
    error: res.error,
  };
}
