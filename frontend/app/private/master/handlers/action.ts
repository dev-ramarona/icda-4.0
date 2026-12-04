"use server";

import { backendFetch } from "@/lib/backend";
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
  const res = await backendFetch<{ error?: string }>(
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
  return {
    success:
      action == "create" ? "Data berhasil dibuat" : "Data berhasil diubah",
    error: "",
  };
}
