"use server";

import { backendFetch, backendQuery, backendUpload } from "@/lib/backend";
import type { masterDateOrder, masterUploadType } from "../models/model";
import { getAccessToken } from "@/lib/session";
import { revalidatePath } from "next/cache";
import type { actionState } from "@/app/private/user/handlers/action";

// Prefix nama input nilai field di form, supaya tidak bentrok dengan
// input kontrol (sub, action, id)
const VALUE_PREFIX = "v_";

// Create / update satu record master. Validasi tipe & format ada di backend.
export async function ActionMaster(
  _prevState: actionState,
  formData: FormData,
): Promise<actionState> {
  const sub = String(formData.get("sub") ?? "").toLowerCase();
  const action = String(formData.get("action") ?? "");
  const id = String(formData.get("id") ?? "");
  if (!/^[a-z0-9]+$/.test(sub)) return { error: "Tabel tidak valid" };
  if (action != "create" && action != "update")
    return { error: "Aksi tidak valid" };
  if (action == "update" && !id) return { error: "Data tidak valid" };

  const values: Record<string, string> = {};
  formData.forEach((value, key) => {
    if (key.startsWith(VALUE_PREFIX) && typeof value === "string")
      values[key.slice(VALUE_PREFIX.length)] = value;
  });

  const token = await getAccessToken();
  const res = await backendFetch<{ error?: string; synced?: number }>(
    `/icda/v1/master/${action}/${sub}`,
    {
      accessToken: token,
      method: action == "create" ? "POST" : "PATCH",
      body: { id, values },
    },
  );
  if (!res.ok) {
    if (res.status == 0) return { error: "Server offline" };
    if (res.data.error) return { error: res.data.error };
    return { error: "Server not found" };
  }
  revalidatePath("/private/master", "layout");
  const synced = res.data.synced
    ? ` · ${res.data.synced.toLocaleString("en-US")} passenger rows updated`
    : "";
  return {
    success:
      (action == "create" ? "Data berhasil dibuat" : "Data berhasil diubah") +
      synced,
    error: "",
  };
}

// Hapus satu record (Charter, Join Flight). Backend mengembalikan data
// penumpang dulu; kalau gagal, record tidak dihapus.
export async function ActionMasterDelete(
  sub: string,
  id: string,
): Promise<{ message?: string; error?: string }> {
  if (!/^[A-Za-z0-9]+$/.test(sub) || !/^[a-f0-9]{24}$/.test(id))
    return { error: "Data tidak valid" };
  const token = await getAccessToken();
  const res = await backendFetch<{ error?: string; synced?: number }>(
    `/icda/v1/master/delete/${sub.toLowerCase()}`,
    { accessToken: token, method: "POST", body: { id } },
  );
  if (!res.ok) {
    if (res.status == 0) return { error: "Server offline" };
    return { error: res.data?.error ?? "Gagal menghapus data" };
  }
  revalidatePath("/private/master", "layout");
  const n = res.data?.synced ?? 0;
  return {
    message: n
      ? `Removed. ${n.toLocaleString("en-US")} passenger rows were put back.`
      : "Removed.",
  };
}

// Upload CSV master. save = false: preview saja.
export async function ActionMasterUpload(
  sub: string,
  formData: FormData,
  save: boolean,
  dateOrder: masterDateOrder = "auto",
): Promise<{ data?: masterUploadType; error?: string }> {
  if (!/^[A-Za-z0-9]+$/.test(sub)) return { error: "Tabel tidak valid" };
  const file = formData.get("file");
  if (!(file instanceof File) || file.size == 0)
    return { error: "Choose a CSV file" };
  if (file.size > 5 * 1024 * 1024) return { error: "File is larger than 5 MB" };
  const token = await getAccessToken();
  const body = new FormData();
  body.set("file", file, file.name);
  const res = await backendUpload<
    masterUploadType & { error?: string; result?: masterUploadType }
  >(
    `/icda/v1/master/upload/${sub.toLowerCase()}${backendQuery({ save: save ? "1" : "0", date_order: dateOrder })}`,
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
  if (save) revalidatePath("/private/master", "layout");
  return { data: res.data };
}
