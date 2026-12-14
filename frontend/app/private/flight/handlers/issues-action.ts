"use server";

import { backendFetch } from "@/lib/backend";
import { getAccessToken } from "@/lib/session";
import { IssueSummaries } from "../models/issues";

type Fail = { error?: string };

// Ringkasan pending error per jenis (kosong kalau user tidak menangani error)
export async function ActionIssueSummary(): Promise<{
  data?: IssueSummaries;
  error?: string;
}> {
  const token = await getAccessToken();
  const res = await backendFetch<IssueSummaries & Fail>(
    "/icda/v1/flight/issues/summary",
    { accessToken: token },
  );
  if (!res.ok) return { error: res.data?.error ?? "Not available" };
  return { data: res.data };
}

// Retry / Ignore satu pending error (penanggung jawab error tanpa permit proses)
export async function ActionIssueRun(
  prmkey: string,
  ignore: boolean,
): Promise<{ ok?: boolean; error?: string }> {
  const token = await getAccessToken();
  const res = await backendFetch<Fail>("/icda/v1/flight/issues/run", {
    accessToken: token,
    method: "POST",
    body: { prmkey, ignore },
  });
  if (!res.ok) {
    if (res.status == 0) return { error: "Server offline" };
    return { error: res.data?.error ?? "Not started" };
  }
  return { ok: true };
}
