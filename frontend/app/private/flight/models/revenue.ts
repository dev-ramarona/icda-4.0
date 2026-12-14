// ============================================================
// Flight Data > Revenue (spesifikasi docs/flight). Semua angka per
// penerbangan fisik; CANCEL hanya untuk cancel %, OPENCI & charter dibuang.
// ============================================================

// Query halaman Revenue (URL). Nilai daftar dipisah koma.
export type RevenueQuery = {
  d?: string; // tanggal yyyy-mm-dd (default tanggal data terakhir)
  al?: string; // airline
  rg?: string; // region
  og?: string; // origin (departure)
  // Aggregates
  sp?: string; // day | week | month
  gb?: string; // "" (flight) | number | route | airline | region | aircraft | bucket | date
  q?: string;
  st?: string; // "" | flown | cancel
  rt?: string; // route (dari klik insight)
  pg?: string;
  limit?: string; // baris per halaman (AssetPagination)
  so?: string; // sort key
  dr?: string; // asc | desc
  cv?: string; // compact | full
  vw?: string; // "" (joined) | mk (per flight marketing, pivot)
};

// Pilihan filter
export type RevenueOptions = {
  min: number; // yymmdd
  max: number;
  airlines: string[];
  departures: string[];
  regions: string[];
};

// Jumlah metrik satu kelompok (rasio dihitung dari jumlah ini)
export type RevenueMetric = {
  key: string | number | null;
  flights: number;
  cancelled: number;
  passengers: number;
  seats: number;
  hours: number;
  revenue: number;
  nta: number;
  yq: number;
  yr: number;
  cost: number;
  profitable: number;
  // Kargo: uang & berat tersendiri, tidak pernah digabung dengan uang tiket
  cargo: number;
  weight: number; // chargeable weight (kg)
  awb: number;
  pieces: number;
  cargo_flights: number; // penerbangan berkargo
};

// Insight halaman Cargo: bentuk sama dengan Revenue, tanpa prime time
export type CargoInsight = Omit<
  RevenueInsight,
  "hours" | "slots" | "prime_from" | "prime_days" | "weekdays"
>;

export type RevenueInsight = {
  empty?: boolean;
  date: number;
  first_date: number;
  last_date: number;
  summary: RevenueMetric;
  airlines: RevenueMetric[];
  regions: RevenueMetric[];
  routes: RevenueMetric[];
  history: RevenueMetric[]; // per tanggal, key = yymmdd
  history_from: number;
  baseline: RevenueMetric; // JUMLAH hari baseline (bagi baseline_days)
  baseline_from: number;
  baseline_to: number;
  baseline_days: number;
  hours: RevenueMetric[]; // key "0".."23"
  slots: RevenueMetric[]; // key "Mon|Morning"
  prime_from: number;
  prime_days: number;
  weekdays: Record<string, number>; // kemunculan tiap hari di periode prime time
};

export type AggColumn = {
  key: string;
  title: string;
  type:
    | "date"
    | "time"
    | "text"
    | "status"
    | "number"
    | "decimal"
    | "percent"
    | "money";
  money?: boolean;
};

export type AggMarketing = {
  number: string;
  status: string;
  passengers: number;
  revenue: number;
};

export type AggRow = Record<string, unknown> & {
  id?: string;
  marketing?: AggMarketing[];
  // Penerbangan join: rincian per flight marketing (porsi, menjumlah ke total)
  children?: AggRow[];
  row_type?: string; // flight | Marketing
  marketing_flight?: string;
};

export type RevenueAggregates = {
  group: string;
  columns: AggColumn[];
  rows: AggRow[];
  total: Record<string, unknown>;
  total_rows: number;
  page: number;
  limit: number;
  sort: string;
  dir: "asc" | "desc";
  from: number;
  to: number;
};
