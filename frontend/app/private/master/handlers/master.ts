import { backendFetch, backendQuery } from "@/lib/backend";
import { getAccessToken } from "@/lib/session";
import { masterRowType, masterTableType, queryMasterType } from "../models/model";

// Tabel master yang boleh dilihat user (sudah difilter per permit di backend)
export async function ListMasterTables() {
  const token = await getAccessToken();
  const res = await backendFetch<{ tables?: masterTableType[] }>(
    "/icda/v1/master/tables",
    { accessToken: token },
  );
  if (!res.ok) return [];
  return res.data.tables ?? [];
}

// Data satu tabel master
export async function ListMasterData(sub: string, querys: queryMasterType) {
  const token = await getAccessToken();
  const res = await backendFetch<{
    data?: masterRowType[];
    total?: number;
    error?: string;
  }>(
    `/icda/v1/master/data/${encodeURIComponent(sub.toLowerCase())}${backendQuery({
      page: querys.page || 1,
      limit: querys.limit || 20,
      search: querys.search,
      date_start: querys.date_start,
      date_end: querys.date_end,
    })}`,
    { accessToken: token },
  );
  if (!res.ok)
    return {
      data: [] as masterRowType[],
      total: 0,
      error:
        res.status == 0
          ? "Server offline"
          : res.data.error || "Gagal mengambil data",
    };
  return { data: res.data.data ?? [], total: res.data.total ?? 0, error: "" };
}
