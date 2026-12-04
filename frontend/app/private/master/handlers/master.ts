import "server-only";
import { apiGet } from "@/lib/api";
import {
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
  const res = await apiGet<{ data?: masterRowType[]; total?: number }>(
    `/icda/v1/master/data/${encodeURIComponent(sub.toLowerCase())}`,
    {
      page: q.page || 1,
      limit: q.limit || 20,
      search: q.search,
      date_start: q.date_start,
      date_end: q.date_end,
    },
  );
  return {
    data: res.data?.data ?? [],
    total: res.data?.total ?? 0,
    error: res.error ?? "",
  };
}
