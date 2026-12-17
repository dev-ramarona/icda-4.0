import type { Paged } from "@/lib/api";
export type queryFlightType = {
  airline_insight: string;
  region_insight: string;
  route_insight: string; // "" = semua route
  insight_dot: string;
  trend_metric: string;
  trend_period: string; // daily | dow | weekly | monthly
  topbot_rank: string;
  topbot_period: string;
  topbot_value: string;
  tbucket_period: string;
  tbucket_value: string;
  dot_start_insight: string;
  dot_end_insight: string;
  dot_start_agregate: string;
  dot_end_agregate: string;
  airline_agregate: string;
  flight_number_agregate: string;
  departure_agregate: string;
  route_agregate: string;
  view_agregate: string; // "" = per flight | "number" = per flight number
  detail_format: string;
  dot_start_detail: string;
  dot_end_detail: string;
  airline_detail: string;
  flight_number_detail: string;
  departure_detail: string;
  route_detail: string;
  search_detail: string;
  page_detail: number;
  fix?: string; // "1" = dibuka dari tombol Fix errors: panel upload langsung terbuka
  search: string;
  page: number;
  limit: number;
};

export type agregatesType = {
  primary_key: string;
  airline_operating: string;
  aircraft_type: string;
  departure: string;
  flight_hour: number;
  flight_number_marketing: string;
  flight_number_join: string;
  flight_number_operating: string;
  flight_status: string;
  day_operating: string;
  date_operating: number;
  month_operating: number;
  time_operating: number;
  time_bucket_operating: string;
  region: string;
  route_operating: string;
  seat_configuration: string;
  total_seat_configuration: number;
  total_passenger: number;
  total_fare_nta: number;
  revenue_perhour: number;
  cost_perhour: number;
  total_taxes_yq: number;
  total_fare_ancillary: number;
  total_fare_q: number;
  total_taxes_yr: number;
  load_factor: number;
  total_cost: number;
  total_revenue: number;
};

// Tabel detail penumpang (psglst_psgdtl). Kolom ditentukan user_format.
export type detailFormatType = {
  key: string;
  title: string;
  sub: string; // REVENUE / MANIFEST
  description?: string;
  can_upload?: boolean; // format Error yang boleh diperbaiki lewat upload
};

// Hasil upload perbaikan format Error (preview / simpan)
export type detailFixUploadType = {
  format: string; // SLSERR / MNFERR
  rows: number;
  changed: number;
  cleared: number;
  same: number;
  recheck: number;
  rejected: number;
  errors: { line: number; key: string; reason: string }[];
  // Nilai tidak wajar: tidak ditolak, tapi harus dikonfirmasi sebelum simpan
  warnings: { line: number; key: string; reason: string }[];
  changes: {
    line: number;
    key: string;
    field: string;
    old: string;
    new: string;
    recheck?: boolean;
  }[];
  columns: string[]; // kolom yang ikut diperbaiki
  ignored: string[]; // kolom di file yang diabaikan (hanya referensi)
  saved: boolean;
};
export type detailFormatsType = {
  formats: detailFormatType[];
  first_date: number; // yymmdd, min input tanggal (dari psglst_psgsmr)
  last_date: number; // yymmdd, max input tanggal & default
};
export type detailColumnType = {
  key: string;
  label: string;
  kind: string; // text, int, decimal, money, yymmdd, yymm, yymmddhhmm
};
export type detailsType = {
  format: detailFormatType;
  columns: detailColumnType[];
  details: Paged<Record<string, unknown>>;
};

// Query key milik tabel detail (juga yang ditulis ke URL tanpa memuat ulang
// halaman, lihat ui/detail/detail.tsx)
export const detailKeys = [
  "detail_format",
  "dot_start_detail",
  "dot_end_detail",
  "airline_detail",
  "flight_number_detail",
  "departure_detail",
  "route_detail",
  "search_detail",
  "page_detail",
  // Filter bar halaman (airline / region / origin, daftar koma): detail ikut
  "al",
  "rg",
  "og",
] as const;

// Filter bar halaman -> parameter backend detail (tabel, download, jumlah)
export const detailPageParams = (q: DetailQuery) => ({
  page_airline: q.al,
  page_region: q.rg,
  page_departure: q.og,
});
export type DetailQuery = Partial<Record<(typeof detailKeys)[number], string>>;

export function pickDetailQuery(querys: object): DetailQuery {
  const out: DetailQuery = {};
  for (const key of detailKeys) {
    const value = (querys as Record<string, unknown>)[key];
    if (value !== undefined && value !== null && value !== "")
      out[key] = String(value);
  }
  return out;
}

export type DetailData = {
  formats: detailFormatType[];
  format: detailFormatType;
  columns: detailColumnType[];
  rows: Record<string, unknown>[];
  total: number;
  date: string;
  rangeDate?: number[];
  error?: string;
};
