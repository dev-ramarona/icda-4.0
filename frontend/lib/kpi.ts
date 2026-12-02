// ============================================================
// KPI configuration: thresholds, status rules, labels, formats.
// Change targets HERE; every tile, chart and table reads from it.
// ============================================================

export type KpiStatus = "good" | "warning" | "critical" | "none";

// Performance thresholds (percent values, 0-100)
export const KPI_TARGET = {
  // Load factor: >= good is healthy, >= warning is watch, below is critical
  lf: { good: 80, warning: 65 },
  // Share of flights where revenue/hour >= cost/hour
  profitableFlights: { good: 60, warning: 40 },
  // Revenue/hour vs cost/hour: ratio >= 1 is break-even.
  // Within this margin above break-even it is "watch".
  breakEvenMargin: 0.05,
};

// Fixed status palette (never reused for normal series)
export const STATUS_COLOR: Record<KpiStatus, string> = {
  good: "#0ca30c",
  warning: "#fab219",
  critical: "#d03b3b",
  none: "#898781",
};

// Status text shown next to the color (status is never color alone)
export const STATUS_LABEL: Record<KpiStatus, string> = {
  good: "On track",
  warning: "Watch",
  critical: "Action needed",
  none: "",
};

// Chart series colors (validated reference palette, light mode)
export const SERIES = {
  primary: "#2a78d6", // main measure (blue)
  compare: "#eb6834", // comparison line, e.g. cost (orange)
  context: "#6250d6", // LF / flights line on the right axis (violet)
  muted: "#c3c2b7", // context / previous period
  grid: "#e1e0d9",
  axis: "#898781",
};

// Original chart gradient colors (dipertahankan sesuai desain awal)
export const GRADIENT = {
  highStart: "#005f78", // normal / profit bar
  highEnd: "#00b8db",
  lowStart: "#ef4444", // below cost / loss bar
  lowEnd: "#ffd230",
  cost: "#ef4444", // cost dashed line
};
// CSS version for legend swatches
export const GRADIENT_CSS = {
  high: `linear-gradient(180deg, ${GRADIENT.highStart} 50%, ${GRADIENT.highEnd})`,
  low: `linear-gradient(180deg, ${GRADIENT.lowStart} 30%, ${GRADIENT.lowEnd})`,
  lf: `linear-gradient(90deg, ${GRADIENT.lowEnd}, ${GRADIENT.highEnd})`,
};

// Status by threshold, higher value = better
export function statusByTarget(
  value: number,
  target: { good: number; warning: number },
): KpiStatus {
  if (!Number.isFinite(value)) return "none";
  if (value >= target.good) return "good";
  if (value >= target.warning) return "warning";
  return "critical";
}

// Status revenue vs cost (break-even rule)
export function statusBreakEven(revenue: number, cost: number): KpiStatus {
  if (!Number.isFinite(revenue) || !Number.isFinite(cost) || cost <= 0)
    return "none";
  const ratio = revenue / cost;
  if (ratio < 1) return "critical";
  if (ratio < 1 + KPI_TARGET.breakEvenMargin) return "warning";
  return "good";
}

// Status from a profit amount
export function statusProfit(profit: number): KpiStatus {
  if (!Number.isFinite(profit)) return "none";
  return profit >= 0 ? "good" : "critical";
}

// Percent change, null when not comparable
export function percentChange(now: number, prev: number): number | null {
  if (!Number.isFinite(now) || !Number.isFinite(prev) || prev === 0)
    return null;
  return ((now - prev) / Math.abs(prev)) * 100;
}

// ------------------------------------------------------------
// Number formatting
// ------------------------------------------------------------

// Compact number: 1.284 / 12,9 rb / 4,2 jt / 1,3 M  (English suffix K/M/B)
export function fmtCompact(value: number, digit = 1): string {
  if (!Number.isFinite(value)) return "-";
  const abs = Math.abs(value);
  const sign = value < 0 ? "-" : "";
  const fix = (n: number) =>
    new Intl.NumberFormat("en-US", { maximumFractionDigits: digit }).format(n);
  if (abs >= 1e12) return `${sign}${fix(abs / 1e12)}T`;
  if (abs >= 1e9) return `${sign}${fix(abs / 1e9)}B`;
  if (abs >= 1e6) return `${sign}${fix(abs / 1e6)}M`;
  if (abs >= 1e4) return `${sign}${fix(abs / 1e3)}K`;
  return new Intl.NumberFormat("en-US", { maximumFractionDigits: 2 }).format(
    value,
  );
}
export const fmtRupiah = (value: number) =>
  Number.isFinite(value) ? `Rp ${fmtCompact(value)}` : "-";
export const fmtPercent = (value: number, digit = 1) =>
  Number.isFinite(value)
    ? `${new Intl.NumberFormat("en-US", { maximumFractionDigits: digit }).format(value)}%`
    : "-";
export const fmtInt = (value: number) =>
  Number.isFinite(value)
    ? new Intl.NumberFormat("en-US", { maximumFractionDigits: 0 }).format(value)
    : "-";

const MONTH = [
  "Jan",
  "Feb",
  "Mar",
  "Apr",
  "May",
  "Jun",
  "Jul",
  "Aug",
  "Sep",
  "Oct",
  "Nov",
  "Dec",
];

// 261127 -> "27 Nov 2026"
export function fmtYymmdd(value: number | string): string {
  const s = String(value).padStart(6, "0");
  if (!/^\d{6}$/.test(s)) return String(value);
  const m = Number(s.slice(2, 4));
  if (m < 1 || m > 12) return String(value);
  return `${s.slice(4, 6)} ${MONTH[m - 1]} 20${s.slice(0, 2)}`;
}

// 202611271530 -> "27 Nov 2026 15:30"
export function fmtYyyymmddhhmm(value: number | string): string {
  const s = String(value);
  if (!/^\d{12}$/.test(s)) return s === "0" ? "-" : s;
  const m = Number(s.slice(4, 6));
  if (m < 1 || m > 12) return s;
  return `${s.slice(6, 8)} ${MONTH[m - 1]} ${s.slice(0, 4)} ${s.slice(8, 10)}:${s.slice(10, 12)}`;
}

// ------------------------------------------------------------
// Column labels & how each column should be displayed
// ------------------------------------------------------------

type ColumnKind =
  | "money"
  | "percent" // already 0-100
  | "ratio" // 0-1, shown as %
  | "int"
  | "decimal"
  | "yymmdd"
  | "datetime"
  | "status"
  | "text";

const COLUMNS: Record<string, { label: string; kind: ColumnKind }> = {
  // Generic
  status: { label: "Status", kind: "status" },
  created: { label: "Created", kind: "datetime" },
  updated: { label: "Updated", kind: "datetime" },

  // Users
  username: { label: "Username", kind: "text" },
  namefull: { label: "Full name", kind: "text" },
  email: { label: "Email", kind: "text" },
  role: { label: "Role", kind: "text" },
  key: { label: "Key", kind: "text" },
  title: { label: "Title", kind: "text" },
  description: { label: "Description", kind: "text" },
  menu: { label: "Menu", kind: "text" },
  sub: { label: "Sub menu", kind: "text" },
  module: { label: "Module", kind: "text" },
  action: { label: "Action", kind: "text" },
  filters: { label: "Data filters", kind: "text" },
  formats: { label: "Formats", kind: "text" },
  permits: { label: "Permits", kind: "text" },
  fields: { label: "Fields", kind: "text" },
  endpoint: { label: "Endpoint", kind: "text" },
  method: { label: "Method", kind: "text" },

  // Flight agregate
  primary_key: { label: "ID", kind: "text" },
  airline_operating: { label: "Airline", kind: "text" },
  aircraft_type: { label: "Aircraft", kind: "text" },
  departure: { label: "Departure", kind: "text" },
  flight_hour: { label: "Flight hours", kind: "decimal" },
  flight_number_marketing: { label: "Flight no. (mkt)", kind: "text" },
  flight_number_join: { label: "Flight no. (join)", kind: "text" },
  flight_number_operating: { label: "Flight no.", kind: "text" },
  flight_status: { label: "Flight status", kind: "text" },
  day_operating: { label: "Day", kind: "text" },
  date_operating: { label: "Date", kind: "yymmdd" },
  month_operating: { label: "Month", kind: "text" },
  time_operating: { label: "Time", kind: "text" },
  time_bucket_operating: { label: "Time slot", kind: "text" },
  region: { label: "Region", kind: "text" },
  route_operating: { label: "Route", kind: "text" },
  seat_configuration: { label: "Seat config", kind: "text" },
  total_seat_configuration: { label: "Seats", kind: "int" },
  total_passenger: { label: "Passengers", kind: "int" },
  total_fare_nta: { label: "Fare NTA", kind: "money" },
  revenue_perhour: { label: "Revenue / hr", kind: "money" },
  cost_perhour: { label: "Cost / hr", kind: "money" },
  total_taxes_yq: { label: "Tax YQ", kind: "money" },
  total_fare_ancillary: { label: "Ancillary", kind: "money" },
  total_fare_q: { label: "Fare Q", kind: "money" },
  total_taxes_yr: { label: "Tax YR", kind: "money" },
  load_factor: { label: "Load factor", kind: "ratio" },
  total_cost: { label: "Total cost", kind: "money" },
  total_revenue: { label: "Total revenue", kind: "money" },

  // Cargo (per penerbangan per route segmen)
  cargo_key: { label: "ID", kind: "text" },
  arrival: { label: "Arrival", kind: "text" },
  registration: { label: "Registration", kind: "text" },
  total_awb: { label: "AWB", kind: "int" },
  total_pieces: { label: "Pieces", kind: "int" },
  total_gross_weight: { label: "Gross weight (kg)", kind: "decimal" },
  total_chargeable_weight: { label: "Chargeable weight (kg)", kind: "decimal" },
  revenue_perkg: { label: "Revenue / kg", kind: "money" },
  cw: { label: "Chargeable weight (kg)", kind: "decimal" },
  awb: { label: "AWB", kind: "int" },
  yield: { label: "Revenue / kg", kind: "money" },

  // Insight (trend / top-bottom / time bucket). Suffix _daily/_monthly handled below
  dot: { label: "Date", kind: "text" },
  day: { label: "Day", kind: "text" },
  route: { label: "Route", kind: "text" },
  tbucket: { label: "Time slot", kind: "text" },
  flight: { label: "Flights", kind: "int" },
  seat: { label: "Seats", kind: "int" },
  pax: { label: "Passengers", kind: "int" },
  lf: { label: "Load factor", kind: "percent" },
  flh: { label: "Flight hours", kind: "decimal" },
  rev: { label: "Revenue", kind: "money" },
  cost: { label: "Cost", kind: "money" },
  rph: { label: "Revenue / hr", kind: "money" },
  cph: { label: "Cost / hr", kind: "money" },
  rpp: { label: "Revenue / pax", kind: "money" },
  profit: { label: "Profit", kind: "money" },
  loss: { label: "Loss", kind: "money" },
  profit_flight: { label: "Profitable flights", kind: "int" },
  loss_flight: { label: "Loss flights", kind: "int" },
  profit_prstnc: { label: "% profitable flights", kind: "percent" },
  loss_prstnc: { label: "% loss flights", kind: "percent" },
  profit_score: { label: "Profit score", kind: "money" },
  loss_score: { label: "Loss score", kind: "money" },
};

// Strip period suffix: "rph_daily" -> "rph"
function baseKey(key: string) {
  return key.replace(/_(daily|monthly)$/, "");
}

export function columnLabel(key: string): string {
  const col = COLUMNS[key] ?? COLUMNS[baseKey(key)];
  if (col) return col.label;
  const text = key.replaceAll("_", " ");
  return text.charAt(0).toUpperCase() + text.slice(1);
}

export function columnKind(key: string): ColumnKind {
  return (COLUMNS[key] ?? COLUMNS[baseKey(key)])?.kind ?? "text";
}

// Format a single cell value as text by its column
export function formatCell(key: string, value: unknown): string {
  if (value === null || value === undefined || value === "") return "-";
  if (Array.isArray(value)) return value.join(", ");
  const num = Number(value);
  switch (columnKind(key)) {
    case "money":
      return fmtRupiah(num);
    case "percent":
      return fmtPercent(num);
    case "ratio":
      return fmtPercent(num * 100);
    case "int":
      return fmtInt(num);
    case "decimal":
      return Number.isFinite(num)
        ? new Intl.NumberFormat("en-US", { maximumFractionDigits: 2 }).format(
            num,
          )
        : String(value);
    case "yymmdd":
      return fmtYymmdd(value as number);
    case "datetime":
      return fmtYyyymmddhhmm(value as number);
    default:
      return String(value);
  }
}

// Status of a record (active / passive / inactive)
export function recordStatus(value: string): KpiStatus {
  if (value === "active") return "good";
  if (value === "passive") return "warning";
  if (value === "inactive") return "critical";
  return "none";
}

// ------------------------------------------------------------
// Tabel detail penumpang: jenis kolom dikirim backend per kolom
// ------------------------------------------------------------

// 2609172130 (yymmddhhmm) -> "17 Sep 2026 21:30"
function fmtYymmddhhmm(value: number | string): string {
  const s = String(value);
  if (!/^\d{10}$/.test(s)) return s === "0" ? "-" : s;
  return `${fmtYymmdd(s.slice(0, 6))} ${s.slice(6, 8)}:${s.slice(8, 10)}`;
}

// 2609 (yymm) -> "Sep 2026"
function fmtYymm(value: number | string): string {
  const s = String(value).padStart(4, "0");
  const m = Number(s.slice(2, 4));
  if (!/^\d{4}$/.test(s) || m < 1 || m > 12) return String(value);
  return `${MONTH[m - 1]} 20${s.slice(0, 2)}`;
}

export function formatByKind(kind: string, value: unknown): string {
  if (value === null || value === undefined || value === "") return "-";
  if (typeof value === "object") return JSON.stringify(value);
  const num = Number(value);
  switch (kind) {
    case "money":
      return fmtRupiah(num);
    case "int":
      return fmtInt(num);
    case "decimal":
      return Number.isFinite(num)
        ? new Intl.NumberFormat("en-US", { maximumFractionDigits: 4 }).format(
            num,
          )
        : String(value);
    case "yymmdd":
      return num === 0 ? "-" : fmtYymmdd(value as number);
    case "yymm":
      return fmtYymm(value as number);
    case "yymmddhhmm":
      return fmtYymmddhhmm(value as number);
    default:
      return String(value);
  }
}

// Kolom angka rata kanan
export const isNumericKind = (kind: string) =>
  ["money", "int", "decimal"].includes(kind);
