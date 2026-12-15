"use server";

import { backendFetch } from "@/lib/backend";
import { getAccessToken } from "@/lib/session";
import { IssueSummaries } from "../models/issues";
import { FixAction, FixResult } from "@/app/private/process/models/process";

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

// Perbaiki beberapa pending error sekaligus (ceklis / tombol per baris)
export async function ActionIssueFix(
  prmkeys: string[],
  action: FixAction,
): Promise<FixResult> {
  const token = await getAccessToken();
  const res = await backendFetch<FixResult>("/icda/v1/flight/issues/fix", {
    accessToken: token,
    method: "POST",
    body: { prmkeys, action },
  });
  if (!res.ok) {
    if (res.status == 0) return { error: "Server offline" };
    return { error: res.data?.error ?? "Not started" };
  }
  return res.data;
}
