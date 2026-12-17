"use server";

import { apiGet } from "@/lib/api";
import { backendQuery } from "@/lib/backend";
import { TrendBucket, TrendPeriod } from "../models/revenue";

// Trend weekly / monthly (Trends and comparison), dimuat saat tab dibuka
export async function ActionTrend(
  page: "revenue" | "cargo",
  period: TrendPeriod,
  filters: {
    date: string;
    airline?: string;
    region?: string;
    departure?: string;
  },
): Promise<{ buckets: TrendBucket[]; error?: string }> {
  if (page !== "revenue" && page !== "cargo") return { buckets: [] };
  if (period !== "week" && period !== "month") return { buckets: [] };
  const q = backendQuery({ period, ...filters });
  const res = await apiGet<{ buckets?: TrendBucket[] }>(
    `/icda/v1/flight/${page}-trend${q}`,
  );
  return { buckets: res.data?.buckets ?? [], error: res.error };
}
