"use server";

import { backendFetch } from "@/lib/backend";
import { getAccessToken } from "@/lib/session";
import { revalidatePath } from "next/cache";
import {
  MnfsmrJob,
  MnfsmrStatus,
  PsglstJob,
  PsglstParams,
} from "../models/process";

type RunResult = { jobid?: string; status?: PsglstJob; error?: string };

// Mulai proses psglst (berjalan di background backend)
export async function ActionPsglstRun(
  params: PsglstParams,
): Promise<RunResult> {
  const token = await getAccessToken();
  const res = await backendFetch<RunResult>("/icda/v1/process/psglst/run", {
    accessToken: token,
    method: "POST",
    body: params,
  });
  if (!res.ok) {
    if (res.status == 0) return { error: "Server offline" };
    return {
      error: res.data?.error ?? "Gagal memulai proses",
      status: res.data?.status,
    };
  }
  return res.data;
}

// Status proses (dipoll halaman selama proses berjalan)
export async function ActionPsglstStatus(): Promise<PsglstJob | null> {
  const token = await getAccessToken();
  const res = await backendFetch<PsglstJob>("/icda/v1/process/psglst/status", {
    accessToken: token,
  });
  return res.ok ? res.data : null;
}

// Segarkan data halaman (error log, riwayat) setelah proses selesai
export async function ActionProcessRefresh() {
  revalidatePath("/private/process", "layout");
}

// Bangun summary manifest untuk semua tanggal (psgdtl pertama s/d kemarin)
export async function ActionMnfsmrRun(): Promise<{
  status?: MnfsmrJob;
  error?: string;
}> {
  const token = await getAccessToken();
  const res = await backendFetch<{ status?: MnfsmrJob; error?: string }>(
    "/icda/v1/process/mnfsmr/run",
    { accessToken: token, method: "POST", body: { all: true } },
  );
  if (!res.ok) {
    if (res.status == 0) return { error: "Server offline" };
    return {
      error: res.data?.error ?? "Gagal memulai rebuild",
      status: res.data?.status,
    };
  }
  return res.data;
}

export async function ActionMnfsmrStatus(): Promise<MnfsmrStatus | null> {
  const token = await getAccessToken();
  const res = await backendFetch<MnfsmrStatus>(
    "/icda/v1/process/mnfsmr/status",
    { accessToken: token },
  );
  return res.ok ? res.data : null;
}
