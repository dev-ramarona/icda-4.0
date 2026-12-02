import { fmtCompact, fmtRupiah } from "@/lib/kpi";
import { cargoMetric } from "../model";

// Nilai satu ukuran kargo sebagai teks (kg / Rupiah)
export function fmtCargo(metric: cargoMetric, value: number): string {
  if (!Number.isFinite(value)) return "-";
  if (metric === "cw") return `${fmtCompact(value)} kg`;
  return fmtRupiah(value);
}

export const asMetric = (value: string | undefined): cargoMetric =>
  value === "cw" || value === "yield" ? value : "rev";
