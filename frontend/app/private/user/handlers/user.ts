import "server-only";
import { apiGet, Paged } from "@/lib/api";
import {
  accountsType,
  formatsType,
  infoType,
  logsType,
  menusType,
  permitsType,
  queryLogType,
  queryUserType,
  rolesType,
  userSummariesType,
} from "../models/model";

// Fetch modul Users (server). Semua lewat apiGet (satu helper bertipe).

const EMPTY_INFO: infoType = {
  permits: [],
  role: "",
  title: "",
  formats: [],
  filters: [],
};
const emptyPaged = <T>(): Paged<T> => ({ data: [], total: 0 });

// Hak akses user yang login (bagian "Your access")
export async function ListInfo() {
  const res = await apiGet<{ caps?: infoType }>("/icda/v1/user/info");
  return res.data?.caps ?? EMPTY_INFO;
}

// Ringkasan kartu KPI (hanya sub yang boleh dilihat)
export async function GetSummary() {
  const res = await apiGet<{ summary?: userSummariesType }>(
    "/icda/v1/user/summary",
  );
  return res.data?.summary ?? {};
}

// Daftar berhalaman satu sub (accounts / roles / formats / permits)
async function list<T>(sub: string, field: string, q: queryUserType) {
  const res = await apiGet<Record<string, Paged<T>>>(`/icda/v1/user/${sub}`, {
    page: q.page || 1,
    limit: q.limit || 10,
    search: q.search,
    issue: q.issue,
  });
  return { ...(res.data?.[field] ?? emptyPaged<T>()), error: res.error };
}
export const ListAccounts = (q: queryUserType) =>
  list<accountsType>("accounts", "accounts", q);
export const ListRoles = (q: queryUserType) =>
  list<rolesType>("roles", "roles", q);
export const ListFormats = (q: queryUserType) =>
  list<formatsType>("formats", "formats", q);
export const ListPermits = (q: queryUserType) =>
  list<permitsType>("permits", "permits", q);

// Activity log (filter tanggal, user, action, menu)
export async function ListLogs(q: queryLogType) {
  const res = await apiGet<{ logs?: Paged<logsType> }>("/icda/v1/user/logs", {
    page: q.page || 1,
    limit: q.limit || 25,
    search: q.search,
    date_start: q.date_start,
    date_end: q.date_end,
    username: q.username,
    action: q.action,
    menu: q.menu,
    issue: q.issue,
  });
  return { ...(res.data?.logs ?? emptyPaged<logsType>()), error: res.error };
}

// Daftar key untuk pilihan di form
async function keys(path: string, field: string) {
  const res = await apiGet<Record<string, string[]>>(`/icda/v1/user/${path}`);
  return res.data?.[field] ?? [];
}
export const ListKeyRoles = () => keys("keyroles", "keyroles");
export const ListKeyFormats = () => keys("keyformats", "keyformats");
export const ListKeyPermits = () => keys("keypermits", "keypermits");

// Menu (pilihan menu/sub untuk form permit & format)
export async function ListMenus() {
  const res = await apiGet<{ menus?: menusType[] }>("/icda/v1/user/menus");
  return res.data?.menus ?? [];
}
