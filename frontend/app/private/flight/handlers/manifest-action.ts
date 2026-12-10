"use server";

import { backendFetch, backendQuery, backendUpload } from "@/lib/backend";
import { getAccessToken } from "@/lib/session";
import {
  ManifestCheckCases,
  ManifestCheckEdit,
  ManifestCheckHistory,
  ManifestCheckRow,
  ManifestCheckUpload,
  ManifestFlight,
  ManifestQuery,
} from "../models/manifest";

type Fail = { error?: string };

function failText(res: { status: number; data: Fail }, fallback: string) {
  if (res.status == 0) return "Server offline";
  return res.data?.error ?? fallback;
}

// Filter halaman (role + airline/origin + tanggal) untuk endpoint manifest
function pageQuery(q: ManifestQuery, extra: Record<string, string> = {}) {
  return backendQuery({
    tab: q.tab,
    date_start: q.ds,
    date_end: q.de,
    airline: q.al,
    departure: q.og,
    ...extra,
  });
}

// Penumpang satu flight (klik baris daftar flight di insight Manifest)
export async function ActionManifestFlight(
  q: ManifestQuery,
  key: string,
): Promise<{ data?: ManifestFlight; error?: string }> {
  const token = await getAccessToken();
  const res = await backendFetch<{ flight?: ManifestFlight } & Fail>(
    `/icda/v1/flight/manifest-flight${pageQuery(q, { key })}`,
    { accessToken: token },
  );
  if (!res.ok) return { error: failText(res, "Passengers not available") };
  return { data: res.data?.flight };
}

// Daftar kupon kasus. queue = semua tanggal: admin = menunggu review (P),
// station = belum dijawab (NC).
export async function ActionManifestCheckCases(
  q: ManifestQuery,
  queue: boolean,
): Promise<{ data?: ManifestCheckCases; error?: string }> {
  const token = await getAccessToken();
  const res = await backendFetch<{ cases?: ManifestCheckCases } & Fail>(
    `/icda/v1/flight/manifest-check/cases${pageQuery(q, queue ? { queue: "1" } : {})}`,
    { accessToken: token },
  );
  if (!res.ok) return { error: failText(res, "Cases not available") };
  return { data: res.data?.cases };
}

// Satu kupon + riwayat
export async function ActionManifestCheckCase(
  q: ManifestQuery,
  key: string,
  cpn: string,
): Promise<{
  data?: { case: ManifestCheckRow; history: ManifestCheckHistory[] };
  error?: string;
}> {
  const token = await getAccessToken();
  const res = await backendFetch<
    { case?: ManifestCheckRow; history?: ManifestCheckHistory[] } & Fail
  >(`/icda/v1/flight/manifest-check/case${pageQuery(q, { key, cpn })}`, {
    accessToken: token,
  });
  if (!res.ok || !res.data?.case)
    return { error: failText(res, "Case not available") };
  return { data: { case: res.data.case, history: res.data.history ?? [] } };
}

// Simpan isian admin (kolom admin + status C/NC)
export async function ActionManifestCheckSave(
  q: ManifestQuery,
  items: ManifestCheckEdit[],
): Promise<{ changed?: number; error?: string }> {
  const token = await getAccessToken();
  const res = await backendFetch<{ changed?: number } & Fail>(
    `/icda/v1/flight/manifest-check${pageQuery(q)}`,
    { method: "POST", body: { items }, accessToken: token },
  );
  if (!res.ok) return { error: failText(res, "Not saved") };
  return { changed: res.data?.changed ?? 0 };
}

// Station: settlement + file bukti untuk kupon di satu flight -> P.
// formData: key, cpn (berulang), settlement, file (berulang)
export async function ActionManifestCheckSubmit(
  q: ManifestQuery,
  formData: FormData,
): Promise<{ changed?: number; error?: string }> {
  const files = formData.getAll("file").filter((f) => f instanceof File);
  if (files.length > 5) return { error: "Up to 5 files at once" };
  const big = files.find((f) => f.size > 2 * 1024 * 1024);
  if (big)
    return { error: `${big.name} is larger than 2 MB. Compress it first` };
  const token = await getAccessToken();
  const body = new FormData();
  body.set("key", String(formData.get("key") ?? ""));
  body.set("settlement", String(formData.get("settlement") ?? ""));
  for (const c of formData.getAll("cpn")) body.append("cpn", String(c));
  for (const f of files) body.append("file", f, f.name);
  const res = await backendUpload<{ changed?: number } & Fail>(
    `/icda/v1/flight/manifest-check/submit${pageQuery(q)}`,
    body,
    token,
  );
  if (!res.ok) return { error: failText(res, "Not sent") };
  return { changed: res.data?.changed ?? 0 };
}

// Lepas file bukti dari kupon (station saat belum Clear, atau admin)
export async function ActionManifestCheckFileDelete(
  q: ManifestQuery,
  key: string,
  cpn: string,
  id: string,
): Promise<{ error?: string }> {
  const token = await getAccessToken();
  const res = await backendFetch<Fail>(
    `/icda/v1/flight/manifest-check/file-delete${pageQuery(q)}`,
    { method: "POST", body: { key, cpn, id }, accessToken: token },
  );
  if (!res.ok) return { error: failText(res, "File not removed") };
  return {};
}

// Upload CSV isian admin. save=false: preview saja. Hanya filter role yang
// dipakai (bukan filter halaman), jadi semua baris dicek terhadap akses.
export async function ActionManifestCheckUpload(
  tab: string,
  formData: FormData,
  save: boolean,
): Promise<{ data?: ManifestCheckUpload; error?: string }> {
  const file = formData.get("file");
  if (!(file instanceof File) || file.size == 0)
    return { error: "Choose a CSV file" };
  if (file.size > 5 * 1024 * 1024) return { error: "File is larger than 5 MB" };
  const token = await getAccessToken();
  const body = new FormData();
  body.set("file", file, file.name);
  const query = backendQuery({ tab, save: save ? "1" : "0" });
  const res = await backendUpload<{ upload?: ManifestCheckUpload } & Fail>(
    `/icda/v1/flight/manifest-check/upload${query}`,
    body,
    token,
  );
  if (!res.ok) return { error: failText(res, "Upload failed") };
  return { data: res.data?.upload };
}
