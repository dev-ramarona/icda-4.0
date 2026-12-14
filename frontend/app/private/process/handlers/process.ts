import "server-only";
import { apiGet, Paged } from "@/lib/api";
import {
  MnfsmrStatus,
  PsglstActlog,
  PsglstConfig,
  PsglstErrlog,
  PsglstJob,
} from "../models/process";

// Fetch modul Process (server)

export async function GetPsglstConfig() {
  return apiGet<PsglstConfig>("/icda/v1/process/psglst/config");
}

export async function GetPsglstStatus() {
  return apiGet<PsglstJob>("/icda/v1/process/psglst/status");
}

// Pending error: datefl kosong = semua tanggal; erpart = jenis; erdvsn = divisi
export async function GetPsglstErrlog(q: {
  datefl?: number;
  erpart?: string;
  erdvsn?: string;
}) {
  return apiGet<
    Paged<PsglstErrlog> & {
      parts?: { _id: string; count: number }[];
      divisions?: string[] | null; // null = semua divisi
    }
  >("/icda/v1/process/psglst/errlog", {
    datefl: q.datefl || undefined,
    erpart: q.erpart || undefined,
    erdvsn: q.erdvsn || undefined,
  });
}

export async function GetPsglstActlog() {
  return apiGet<Paged<PsglstActlog>>("/icda/v1/process/psglst/actlog");
}

export async function GetMnfsmrStatus() {
  return apiGet<MnfsmrStatus>("/icda/v1/process/mnfsmr/status");
}
