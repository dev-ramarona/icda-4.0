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

export async function GetPsglstErrlog(datefl?: number) {
  return apiGet<Paged<PsglstErrlog>>("/icda/v1/process/psglst/errlog", {
    datefl: datefl || undefined,
  });
}

export async function GetPsglstActlog() {
  return apiGet<Paged<PsglstActlog>>("/icda/v1/process/psglst/actlog");
}

export async function GetMnfsmrStatus() {
  return apiGet<MnfsmrStatus>("/icda/v1/process/mnfsmr/status");
}
