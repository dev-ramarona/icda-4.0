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
  search: string;
  page: number;
  limit: number;
};

export type initialsType = {
  airlines: string[];
  regions: string[];
  dates: number[];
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

export type logType = {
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
  details: LibRespage<Record<string, unknown>[]>;
};

export type InsightType = {
  card_kpi: InsightTypeKpi;
  trend_revph: InsightTypeTrend[]; // harian 31 hari (dipakai KPI)
  trend_chart?: InsightTypeTrend[]; // data chart trend sesuai trend_period
  trend_period?: string;
  top_bottom: InsightTypeTopbot[];
  time_bucket: InsightTypeTbucket[];
  routes?: string[]; // route yang terbang (airline + region, 31 hari) untuk dropdown
  topbot_by?: string; // route | flight (satu route dipilih)
};
export type InsightTypeKpi = {
  rph: number;
  rphprv: number;
  rpp: number;
  rppprv: number;
  pax: number;
  paxprv: number;
  lf: number;
  lfprv: number;
  flh: number;
  flhprv: number;
  cph: number;
  cphprv: number;
  profit: number;
  profitprv: number;
  profit_prstnc: number;
  profit_prstncprv: number;
  flight: number;
  flightprv: number;
  date: number;
};
export type InsightTypeTrend = {
  dot: string;
  day: string;
  date: number;
  cph: number;
  flight: number;
  seat: number;
  pax: number;
  lf: number;
  flh: number;
  rev: number;
  cost: number;
  rph: number;
  rpp: number;
  profit_flight: number;
  profit: number;
  profit_prstnc: number;
  profit_score: number;
};
export type InsightTypeTopbot = {
  route: string;
  cph: number;
  flight_daily: number;
  seat_daily: number;
  pax_daily: number;
  lf_daily: number;
  flh_daily: number;
  rev_daily: number;
  cost_daily: number;
  rph_daily: number;
  rpp_daily: number;
  profit_flight_daily: number;
  profit_daily: number;
  loss_daily: number;
  profit_prstnc_daily: number;
  profit_score_daily: number;
  loss_prstnc_daily: number;
  loss_score_daily: number;
  flight_monthly: number;
  seat_monthly: number;
  pax_monthly: number;
  lf_monthly: number;
  flh_monthly: number;
  rev_monthly: number;
  cost_monthly: number;
  rph_monthly: number;
  rpp_monthly: number;
  profit_flight_monthly: number;
  profit_monthly: number;
  loss_monthly: number;
  profit_prstnc_monthly: number;
  profit_score_monthly: number;
  loss_prstnc_monthly: number;
  loss_score_monthly: number;
};
export type InsightTypeTbucket = {
  tbucket: string;
  cph: number;
  flight: number;
  seat: number;
  pax: number;
  lf: number;
  flh: number;
  rev: number;
  cost: number;
  rph: number;
  rpp: number;
  profit_flight: number;
  profit: number;
  profit_prstnc: number;
  profit_score: number;
};

// Flight list per airline + flight number (flight number join, kalau
// kosong flight number biasa). Kolom cargo_* hanya terisi kalau cargo=true.
export type FlightReportRowType = {
  airline: string;
  flight_number: string;
  joined: boolean;
  marketing: string[]; // flight number asli yang digabung
  routes: string[];
  regions: string[];
  flight: number;
  days: number;
  seat: number;
  pax: number;
  lf: number;
  flh: number;
  rev: number;
  cost: number;
  profit: number;
  rph: number;
  cph: number;
  rpp: number;
  profit_flight: number;
  profit_prstnc: number;
  cargo_flight: number;
  cargo_awb: number;
  cargo_cw: number;
  cargo_rev: number;
  cargo_yield: number;
  total_rev: number;
};
export type FlightReportType = {
  start: number; // yymmdd
  end: number; // yymmdd
  cargo: boolean;
  total: FlightReportRowType;
  rows: FlightReportRowType[];
};

// Pilihan dropdown route insight untuk "tanpa filter route"
export const ALL_ROUTES = "All routes";
