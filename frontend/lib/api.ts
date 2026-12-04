import "server-only";
import { backendFetch, backendQuery } from "./backend";
import { getAccessToken } from "./session";

// Fetch GET ke backend dari server (page / layout) dengan token user.
// Satu helper bertipe untuk semua modul: { data } atau { data: null, error }.
export type ApiResult<T> = { data: T | null; error?: string };

export async function apiGet<T>(
  path: string,
  params?: Record<string, string | number | undefined | null>,
): Promise<ApiResult<T>> {
  const token = await getAccessToken();
  const res = await backendFetch<T & { error?: string }>(
    `${path}${params ? backendQuery(params) : ""}`,
    { accessToken: token },
  );
  if (!res.ok)
    return {
      data: null,
      error:
        res.status === 0
          ? "Server offline"
          : (res.data?.error ?? "Server not available"),
    };
  return { data: res.data };
}

// Daftar berhalaman dari backend user_* / master: { data, total }
export type Paged<T> = { data: T[]; total: number };
