import "server-only";
import { apiGet } from "@/lib/api";
import {
  masterMissingType,
  masterRowType,
  masterTableType,
  queryMasterType,
} from "../models/model";

// Fetch modul Master (server), lewat apiGet seperti modul lain

// Tabel master yang boleh dilihat user (sudah difilter per permit di backend)
export async function ListMasterTables() {
  const res = await apiGet<{ tables?: masterTableType[] }>(
    "/icda/v1/master/tables",
  );
  return res.data?.tables ?? [];
}

// Data satu tabel master
export async function ListMasterData(sub: string, q: queryMasterType) {
  const eq: Record<string, string> = {};
  for (const [key, value] of Object.entries(q.eq ?? {}))
    if (value) eq[`eq_${key}`] = value;
  const res = await apiGet<{
    data?: masterRowType[];
    total?: number;
    blank?: number;
  }>(`/icda/v1/master/data/${encodeURIComponent(sub.toLowerCase())}`, {
    page: q.page || 1,
    limit: q.limit || 20,
    search: q.search,
    date_start: q.date_start,
    date_end: q.date_end,
    blank: q.blank,
    ...eq,
  });
  return {
    data: res.data?.data ?? [],
    total: res.data?.total ?? 0,
    blank: res.data?.blank,
    error: res.error ?? "",
  };
}

// Data yang belum lengkap di master menurut Pending errors (tabel dengan missing)
export async function ListMasterMissing(sub: string) {
  const res = await apiGet<{ items?: masterMissingType[]; total?: number }>(
    `/icda/v1/master/missing/${encodeURIComponent(sub.toLowerCase())}`,
  );
  return { items: res.data?.items ?? [], total: res.data?.total ?? 0 };
}
