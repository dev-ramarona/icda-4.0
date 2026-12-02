// Query halaman Flight Data > Cargo
export type queryCargoType = {
  airline_insight: string;
  region_insight: string;
  insight_dot: string;
  trend_period: string; // daily | weekly | monthly
  trend_metric: string; // rev | cw | yield
  slot_period: string; // daily | monthly
  slot_metric: string; // rev | cw | yield
  dot_start_agregate: string;
  dot_end_agregate: string;
  airline_agregate: string;
  flight_number_agregate: string;
  departure_agregate: string;
  route_agregate: string;
  page: number;
  limit: number;
};

export type cargoMetric = "rev" | "cw" | "yield";

// Angka ringkas satu periode (flight = penerbangan unik, cw = kg)
export type CargoMetricType = {
  flight: number;
  awb: number;
  cw: number;
  rev: number;
  yield: number;
};

export type CargoKpiType = {
  date: number; // yymmdd data yang dipakai
  now: CargoMetricType;
  prev: CargoMetricType; // rata-rata harian hari-hari sebelumnya
  days: number;
};

export type CargoTrendType = CargoMetricType & { label: string; date: number };
export type CargoGroupType = CargoMetricType & { key: string };

export type CargoInsightType = {
  kpi: CargoKpiType;
  trend: CargoTrendType[];
  trend_period: string;
  routes: CargoGroupType[];
  time_bucket: { daily: CargoGroupType[]; monthly: CargoGroupType[] };
};

export type CargoInitialType = {
  airlines: string[];
  regions: string[];
  dates: number[];
};

// Satu baris tabel (1 penerbangan per route segmen)
export type CargoRowType = {
  cargo_key: string;
  primary_key: string;
  date_operating: number;
  day_operating: string;
  time_operating: number;
  time_bucket_operating: string;
  airline_operating: string;
  flight_number_operating: string;
  departure: string;
  arrival: string;
  route_operating: string;
  region: string;
  aircraft_type: string;
  registration: string;
  total_awb: number;
  total_pieces: number;
  total_gross_weight: number;
  total_chargeable_weight: number;
  total_revenue: number;
  revenue_perkg: number;
};

// Label & format tiap ukuran (dipakai KPI, chart, tooltip)
export const CARGO_METRIC: Record<
  cargoMetric,
  { label: string; unit: string }
> = {
  rev: { label: "Revenue", unit: "IDR" },
  cw: { label: "Chargeable weight", unit: "kg" },
  yield: { label: "Revenue / kg", unit: "IDR/kg" },
};
