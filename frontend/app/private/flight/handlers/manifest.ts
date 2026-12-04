import "server-only";
import { apiGet } from "@/lib/api";
import {
  ManifestInsight,
  ManifestOptions,
  ManifestQuery,
} from "../models/manifest";

// Tab yang boleh dibuka + rentang data detail penumpang
export async function GetManifestOptions() {
  return apiGet<ManifestOptions>("/icda/v1/flight/manifest-options");
}

// Insight satu tab (tanggal & filter sudah lengkap)
export async function GetManifestInsight(q: ManifestQuery) {
  const res = await apiGet<{ insight?: ManifestInsight }>(
    "/icda/v1/flight/manifest-insight",
    {
      tab: q.tab,
      date_start: q.ds,
      date_end: q.de,
      airline: q.al,
      departure: q.og,
    },
  );
  return { data: res.data?.insight ?? null, error: res.error };
}
