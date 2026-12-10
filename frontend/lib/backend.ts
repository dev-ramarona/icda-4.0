// Dipakai di server (server component, server action, middleware) saja
const backendHost = process.env.BACKEND_DOMAIN;
if (!backendHost) {
  // Sebelumnya cek ini tidak pernah jalan karena string template selalu terisi
  console.error("BACKEND_DOMAIN belum diset di environment server");
}
// BACKEND_PORT opsional, default 8083
const backendDomain = `http://${backendHost ?? "localhost"}:${process.env.BACKEND_PORT || "8083"}`;
const InternalApiKey = process.env.INTERNAL_API_KEY;
type BackendOptions = {
  method?: "GET" | "POST" | "PUT" | "DELETE" | "PATCH";
  body?: unknown;
  accessToken?: string;
  clientIp?: string;
};
// IP asli user dari request yang sedang berjalan (untuk activity log dan
// rate limit di backend). Di luar request (mis. build) = undefined.
async function requestIp(): Promise<string | undefined> {
  try {
    const { headers } = await import("next/headers");
    const h = await headers();
    return (
      h.get("x-forwarded-for")?.split(",")[0].trim() ||
      h.get("x-real-ip") ||
      undefined
    );
  } catch {
    return undefined;
  }
}

// Kirim file (multipart/form-data). Content-Type diisi fetch (boundary).
export async function backendUpload<anyParam>(
  path: string,
  form: FormData,
  accessToken?: string,
): Promise<{ ok: boolean; status: number; data: anyParam }> {
  const clientIp = await requestIp();
  try {
    const res = await fetch(`${backendDomain}${path}`, {
      method: "POST",
      headers: {
        "X-Internal-Api-Key": InternalApiKey ?? "",
        ...(accessToken ? { Authorization: `Bearer ${accessToken}` } : {}),
        ...(clientIp ? { "X-Forwarded-For": clientIp } : {}),
      },
      body: form,
      cache: "no-store",
    });
    const data = (await res.json().catch(() => ({}))) as anyParam;
    return { ok: res.ok, status: res.status, data };
  } catch {
    const data = { error: "Tidak dapat terhubung ke server" } as anyParam;
    return { ok: false, status: 0, data: data };
  }
}

export async function backendFetch<anyParam>(
  path: string,
  opts: BackendOptions = {},
): Promise<{ ok: boolean; status: number; data: anyParam }> {
  const clientIp = opts.clientIp ?? (await requestIp());
  try {
    const res = await fetch(`${backendDomain}${path}`, {
      method: opts.method ?? "GET",
      headers: {
        "Content-Type": "application/json",
        "X-Internal-Api-Key": InternalApiKey ?? "",
        ...(opts.accessToken
          ? { Authorization: `Bearer ${opts.accessToken}` }
          : {}),
        // IP asli user, dipakai backend untuk rate limit login per user
        ...(clientIp ? { "X-Forwarded-For": clientIp } : {}),
      },
      body: opts.body ? JSON.stringify(opts.body) : undefined,
      cache: "no-store",
    });
    const data = (await res.json().catch(() => ({}))) as anyParam;
    return { ok: res.ok, status: res.status, data };
  } catch {
    const data = { error: "Tidak dapat terhubung ke server" } as anyParam;
    return { ok: false, status: 0, data: data };
  }
}

// Bangun query string yang aman (nilai di-encode, nilai kosong dibuang)
export function backendQuery(
  params: Record<string, string | number | undefined | null>,
) {
  const search = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== null && value !== "")
      search.set(key, String(value));
  });
  const query = search.toString();
  return query ? `?${query}` : "";
}
