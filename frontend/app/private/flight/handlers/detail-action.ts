"use server";

import { backendQuery, backendUpload } from "@/lib/backend";
import { getAccessToken } from "@/lib/session";
import { revalidatePath } from "next/cache";
import {
  DetailQuery,
  detailFixUploadType,
  pickDetailQuery,
} from "../models/model";
import { LoadDetail } from "./flight";

// Upload perbaikan format Revenue Error / Manifest Error. save = false: preview.
export async function ActionDetailFixUpload(
  format: string,
  formData: FormData,
  save: boolean,
  confirm = false, // nilai tidak wajar sudah dicek user
): Promise<{ data?: detailFixUploadType; error?: string }> {
  if (!/^FMT:FLIGHT:(REVENUE|MANIFEST):DETAIL:ERROR$/.test(format))
    return { error: "Upload is only for the error formats" };
  const file = formData.get("file");
  if (!(file instanceof File) || file.size == 0)
    return { error: "Choose a CSV file" };
  if (file.size > 5 * 1024 * 1024) return { error: "File is larger than 5 MB" };
  const token = await getAccessToken();
  const body = new FormData();
  body.set("file", file, file.name);
  const res = await backendUpload<
    detailFixUploadType & { error?: string; result?: detailFixUploadType }
  >(
    `/icda/v1/flight/details/upload${backendQuery({ format, save: save ? "1" : "0", confirm: confirm ? "1" : undefined })}`,
    body,
    token,
  );
  if (!res.ok) {
    if (res.status == 0) return { error: "Server offline" };
    return {
      error: res.data?.error ?? "Upload failed",
      data: res.data?.result,
    };
  }
  if (save) revalidatePath("/private/flight", "layout");
  return { data: res.data };
}

// Muat ulang tabel detail saja (ganti format / filter / halaman detail),
// tanpa menjalankan ulang insight & aggregates di halaman.
export async function ActionLoadDetail(query: DetailQuery, sub?: string) {
  const page = sub === "REVENUE" || sub === "MANIFEST" ? sub : undefined;
  return LoadDetail(pickDetailQuery(query), page);
}
