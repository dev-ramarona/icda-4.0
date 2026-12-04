// Kamus metrik Revenue (docs/flight 05): nilai dihitung dari jumlah,
// rasio tidak pernah dirata-rata. unit menentukan sumbu & format.

import { RevenueMetric } from "../../models/revenue";
import { div, fmtDec, fmtKg, fmtNum, fmtPct, fmtRp } from "./lib";
import { DeltaKind, Good } from "./lib";

export type Unit =
  | "total"
  | "rate"
  | "fare"
  | "profit"
  | "profit_rate"
  | "percent"
  | "people"
  | "per_flight"
  | "flight"
  | "cargo_total"
  | "cargo_kg"
  | "kg"
  | "kg_flight";

export type MetricDef = {
  key: string;
  label: string;
  unit: Unit;
  value: (m: RevenueMetric) => number | null;
  format: (v: number | null) => string;
  delta: DeltaKind;
  good?: Good;
  reference?: boolean; // pembanding (cost, cost/hour): selalu garis
  lossRule?: boolean; // merah kalau tiket di bawah biaya (rugi / di bawah cost per hour)
  count?: boolean; // jumlah (dirata-rata per hari di prime time)
};

// Satuan uang yang berbeda tidak boleh digabung dalam satu chart
// (memilih satu otomatis melepas yang lain). Uang kargo terpisah dari
// uang tiket, jadi kargo tidak pernah tampil bersama revenue/cost tiket.
export const MONEY_UNITS: Unit[] = [
  "total",
  "rate",
  "fare",
  "profit",
  "profit_rate",
  "cargo_total",
  "cargo_kg",
];

const profit = (m: RevenueMetric) => m.revenue - m.cost;

export const METRICS: MetricDef[] = [
  {
    key: "revenue",
    label: "Ticket revenue",
    unit: "total",
    value: (m) => m.revenue,
    format: fmtRp,
    delta: "count",
    good: "up",
    lossRule: true,
    count: true,
  },
  {
    key: "cost",
    label: "Cost",
    unit: "total",
    value: (m) => m.cost,
    format: fmtRp,
    delta: "count",
    reference: true,
    count: true,
  },
  {
    key: "profit",
    label: "Profit / loss",
    unit: "profit",
    value: profit,
    format: fmtRp,
    delta: "amount",
    good: "up",
    count: true,
    lossRule: true,
  },
  {
    key: "rph",
    label: "Revenue per hour",
    unit: "rate",
    value: (m) => div(m.revenue, m.hours),
    format: fmtRp,
    delta: "count",
    good: "up",
    lossRule: true,
  },
  {
    key: "cph",
    label: "Cost per hour",
    unit: "rate",
    value: (m) => div(m.cost, m.hours),
    format: fmtRp,
    delta: "count",
    good: "down",
    reference: true,
  },
  {
    key: "pph",
    label: "Profit / loss per hour",
    unit: "profit_rate",
    value: (m) => div(profit(m), m.hours),
    format: fmtRp,
    delta: "amount",
    good: "up",
    lossRule: true,
  },
  {
    key: "rpp",
    label: "Revenue per passenger",
    unit: "fare",
    value: (m) => div(m.revenue, m.passengers),
    format: fmtRp,
    delta: "count",
    good: "up",
  },
  {
    key: "lf",
    label: "Load factor",
    unit: "percent",
    value: (m) => div(m.passengers, m.seats),
    format: fmtPct,
    delta: "points",
    good: "up",
  },
  {
    key: "pax",
    label: "Passengers",
    unit: "people",
    value: (m) => m.passengers,
    format: fmtNum,
    delta: "count",
    count: true,
  },
  {
    key: "ppf",
    label: "Passengers per flight",
    unit: "per_flight",
    value: (m) => div(m.passengers, m.flights),
    format: fmtDec,
    delta: "count",
    good: "up",
  },
  {
    key: "flights",
    label: "Flights",
    unit: "flight",
    value: (m) => m.flights,
    format: fmtNum,
    delta: "count",
    count: true,
  },
  // Kargo: uang tersendiri (satuan cargo_*), tanpa per hour / per flight, tidak pernah digabung dengan
  // uang tiket dalam satu chart. Bisa dipasangkan dengan Passengers,
  // Flights, Load factor. Tidak punya cost sendiri, jadi tanpa profit.
  {
    key: "cargo",
    label: "Cargo revenue",
    unit: "cargo_total",
    value: (m) => m.cargo,
    format: fmtRp,
    delta: "count",
    good: "up",
    count: true,
  },
  {
    key: "cargo_kg",
    label: "Cargo yield per kg",
    unit: "cargo_kg",
    value: (m) => div(m.cargo, m.weight),
    format: fmtRp,
    delta: "count",
    good: "up",
  },
  // Berat kargo: satuan kg (bukan uang), bisa dipasangkan dengan uang kargo
  {
    key: "weight",
    label: "Chargeable weight",
    unit: "kg",
    value: (m) => m.weight,
    format: fmtKg,
    delta: "count",
    good: "up",
    count: true,
  },
  {
    key: "wpf",
    label: "Kg per flight",
    unit: "kg_flight",
    value: (m) => div(m.weight, m.flights),
    format: fmtKg,
    delta: "count",
    good: "up",
  },
];

export const metricOf = (key: string) => METRICS.find((m) => m.key === key)!;

// Metrik per halaman (urutan baris tabel Trends)
export const TICKET_METRICS = [
  "revenue",
  "cost",
  "profit",
  "rph",
  "cph",
  "pph",
  "rpp",
  "lf",
  "pax",
  "ppf",
  "flights",
  "cargo",
  "weight",
];
export const CARGO_METRICS = [
  "cargo",
  "weight",
  "cargo_kg",
  "wpf",
  "flights",
  "pax",
  "lf",
  "ppf",
];
