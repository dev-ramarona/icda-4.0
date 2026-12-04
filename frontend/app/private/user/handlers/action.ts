"use server";

import { backendFetch } from "@/lib/backend";
import { getAccessToken, TokenPair } from "@/lib/session";
import { revalidatePath } from "next/cache";
import { filtersType } from "../models/model";

export type actionState = {
  error?: string;
  success?: string;
};

// Create / Update account
export async function ActionAccount(
  _prevState: { error?: string },
  formData: FormData,
): Promise<actionState> {
  const username = String(formData.get("username") ?? "").trim();
  const password = String(formData.get("password") ?? "");
  const namefull = String(formData.get("namefull") ?? "").trim();
  const email = String(formData.get("email") ?? "").trim();
  const role = String(formData.get("role") ?? "");
  const status = String(formData.get("status") ?? "");
  const action = String(formData.get("action") ?? "");

  // Logic gate
  const errField = { error: "Semua field wajib di isi" };
  if (action == "create" && !password) return errField;
  if (!namefull || !email || !role || !status || !username) return errField;
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email))
    return { error: "Format email tidak valid" };

  // Create api
  let api: string;
  if (action == "create") {
    api = "/icda/v1/user/create/account";
  } else api = "/icda/v1/user/update/account";

  // Hit API
  const token = await getAccessToken();
  const res = await backendFetch<TokenPair & { error?: string }>(api, {
    accessToken: token,
    method: action == "create" ? "POST" : "PATCH",
    body: { username, password, namefull, email, role, status },
  });

  // failed
  if (!res.ok) {
    if (res.status == 0) return { error: "Server offline" };
    if (res.data.error) return { error: res.data.error };
    return { error: "Server not found" };
  }

  // Success
  revalidatePath("/private/user", "layout");
  return { success: `Success ${action} Account`, error: "" };
}

// Kirim create/update ke backend dan terjemahkan error
async function submitUser(
  db: string,
  action: string,
  body: object,
  label: string,
): Promise<actionState> {
  const api = `/icda/v1/user/${action == "create" ? "create" : "update"}/${db}`;
  const token = await getAccessToken();
  const res = await backendFetch<{ error?: string }>(api, {
    accessToken: token,
    method: action == "create" ? "POST" : "PATCH",
    body,
  });
  if (!res.ok) {
    if (res.status == 0) return { error: "Server offline" };
    if (res.data.error) return { error: res.data.error };
    return { error: "Server not found" };
  }
  revalidatePath("/private/user", "layout");
  return { success: `Success ${action} ${label}`, error: "" };
}

// "FLIGHT/REVENUE" -> ["FLIGHT", "REVENUE"]
function splitMenuSub(value: FormDataEntryValue | null) {
  const [menu = "", sub = ""] = String(value ?? "").split("/");
  return { menu, sub };
}

// Create / Update role
export async function ActionRole(
  _prevState: { error?: string },
  formData: FormData,
): Promise<actionState> {
  const key = String(formData.get("key") ?? "").trim();
  const title = String(formData.get("title") ?? "").trim();
  const description = String(formData.get("description") ?? "").trim();
  const field = formData.getAll("field");
  const operator = formData.getAll("operator");
  const value = formData.getAll("value");
  const formats = formData.getAll("formats").map(String).filter(Boolean);
  const permits = formData.getAll("permits").map(String).filter(Boolean);
  const status = String(formData.get("status") ?? "");
  const action = String(formData.get("action") ?? "");

  // Logic gate
  const errField = { error: "Key, title, permits dan status wajib di isi" };
  if (!key || !title || permits.length === 0 || !status) return errField;

  // Filter: baris dengan field kosong diabaikan (filter kosong = semua data)
  const filters: filtersType[] = [];
  for (let i = 0; i < field.length; i++) {
    const name = String(field[i] ?? "").trim();
    if (!name) continue;
    const values = String(value[i] ?? "")
      .split("|")
      .map((v) => v.trim())
      .filter(Boolean);
    if (values.length === 0)
      return { error: `Value filter "${name}" wajib di isi` };
    filters.push({
      field: name,
      operator: String(operator[i] || "in"),
      value: values,
    });
  }

  return submitUser(
    "role",
    action,
    { key, title, description, filters, formats, permits, status },
    "Role",
  );
}

// Create / Update Format
export async function ActionFormat(
  _prevState: { error?: string },
  formData: FormData,
): Promise<actionState> {
  const title = String(formData.get("title") ?? "").trim();
  const description = String(formData.get("description") ?? "").trim();
  const { menu, sub } = splitMenuSub(formData.get("menusub"));
  const moduleName = String(formData.get("module") ?? "")
    .trim()
    .toUpperCase();
  // Key = FMT:<MENU>:<SUB>:<MODULE>:<NAMA>; saat create dibentuk dari nama
  const name = String(formData.get("format_name") ?? "")
    .trim()
    .toUpperCase();
  const fields = formData.getAll("fields").map(String).filter(Boolean);
  const status = String(formData.get("status") ?? "");
  const action = String(formData.get("action") ?? "");
  const key =
    action == "create"
      ? name && `FMT:${menu}:${sub}:${moduleName}:${name}`
      : String(formData.get("key") ?? "").trim();

  // Logic gate
  if (
    !key ||
    !title ||
    !menu ||
    !sub ||
    !moduleName ||
    fields.length === 0 ||
    !status
  )
    return { error: "Semua field wajib di isi" };

  return submitUser(
    "format",
    action,
    {
      key,
      title,
      description,
      menu,
      sub,
      module: moduleName,
      fields,
      status,
    },
    "Format",
  );
}

// Create / Update permit. Key PMT:<MENU>:<SUB>:<MODULE>:<ACTION> dibentuk
// backend; saat update hanya title, description, endpoint, status.
export async function ActionPermit(
  _prevState: { error?: string },
  formData: FormData,
): Promise<actionState> {
  const key = String(formData.get("key") ?? "");
  const title = String(formData.get("title") ?? "").trim();
  const { menu, sub } = splitMenuSub(formData.get("menusub"));
  const moduleName = String(formData.get("module") ?? "")
    .trim()
    .toUpperCase();
  const actionName = String(formData.get("permit_action") ?? "")
    .trim()
    .toUpperCase();
  const method = String(formData.get("method") ?? "");
  const description = String(formData.get("description") ?? "").trim();
  const endpoint = String(formData.get("endpoint") ?? "").trim();
  const status = String(formData.get("status") ?? "");
  const action = String(formData.get("action") ?? "");

  // Logic gate
  const errField = { error: "Semua field wajib di isi" };
  if (!title || !status || !endpoint) return errField;
  if (
    action == "create" &&
    (!menu || !sub || !moduleName || !actionName || !method)
  )
    return errField;
  if (action != "create" && !key) return errField;

  return submitUser(
    "permit",
    action,
    {
      key,
      title,
      description,
      menu,
      sub,
      module: moduleName,
      action: actionName,
      method,
      endpoint,
      status,
    },
    "Permit",
  );
}
