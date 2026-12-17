"use server";

import { backendFetch, backendQuery } from "@/lib/backend";
import { getAccessToken } from "@/lib/session";

// Jumlah per pilihan untuk badge pemilih (kosong kalau gagal: badge disembunyikan)
async function counts(path: string): Promise<Record<string, number>> {
  const token = await getAccessToken();
  const res = await backendFetch<{ counts?: Record<string, number> }>(path, {
    accessToken: token,
  });
  return res.ok ? (res.data?.counts ?? {}) : {};
}

// Baris per format Detail di rentang tanggal
export async function ActionDetailFormatCounts(
  sub: string,
  dateStart: string,
  dateEnd: string,
  page: Record<string, string | undefined> = {}, // filter bar halaman
) {
  return counts(
    `/icda/v1/flight/detail-format-counts${backendQuery({ sub, date_start: dateStart, date_end: dateEnd, ...page })}`,
  );
}

// Kasus "perlu dicek" per tab Manifest
export async function ActionManifestTabCounts(q: {
  ds?: string;
  de?: string;
  al?: string;
  og?: string;
}) {
  return counts(
    `/icda/v1/flight/manifest-tab-counts${backendQuery({ date_start: q.ds, date_end: q.de, airline: q.al, departure: q.og })}`,
  );
}
