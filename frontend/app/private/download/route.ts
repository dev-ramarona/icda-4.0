import { NextRequest } from "next/server";
import { getAccessToken } from "@/lib/session";

// Download CSV: diteruskan (stream) dari backend ke browser tanpa
// ditampung di memori, jadi file besar tetap aman. Backend hanya bisa
// diakses dari server Next (internal key + token), bukan dari browser.
// Hanya tujuan di bawah yang boleh dipakai.
const backendHost = process.env.BACKEND_DOMAIN ?? "localhost";
const backendDomain = `http://${backendHost}:${process.env.BACKEND_PORT || "8083"}`;

function targetPath(target: string): string | null {
  if (target === "flight-details") return "/icda/v1/flight/details/download";
  if (target === "flight-revenue")
    return "/icda/v1/flight/revenue-aggregates/download";
  if (target === "flight-manifest-check")
    return "/icda/v1/flight/manifest-check/template";
  if (target === "flight-manifest-cases")
    return "/icda/v1/flight/manifest-cases/download";
  if (target === "process-errlog")
    return "/icda/v1/process/psglst/errlog/download";
  if (target === "flight-cargo")
    return "/icda/v1/flight/cargo-aggregates/download";
  const user = /^user-(account|role|format|permit|log)$/.exec(target);
  if (user) return `/icda/v1/user/download/${user[1]}`;
  const template = /^master-template-([A-Z0-9]+)$/.exec(target);
  if (template) return `/icda/v1/master/template/${template[1]}`;
  const master = /^master-([A-Z0-9]+)$/.exec(target);
  if (master) return `/icda/v1/master/download/${master[1]}`;
  return null;
}

// Halaman kecil kalau gagal (link download membuka tab/halaman ini)
function failed(status: number, message: string) {
  const safe = message.replace(/[<>&"]/g, "");
  const html = `<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Download gagal</title></head>
<body style="font-family:system-ui,sans-serif;background:#f1f5f9;color:#0f172a;display:flex;min-height:100vh;align-items:center;justify-content:center;margin:0;padding:16px">
<div style="background:#fff;border-radius:12px;padding:24px;max-width:420px;box-shadow:0 1px 3px #0002">
<h1 style="font-size:18px;margin:0 0 8px">Download gagal</h1>
<p style="margin:0 0 16px;color:#475569">${safe}</p>
<a href="javascript:history.back()" style="color:#075985;font-weight:600">Kembali</a></div></body></html>`;
  return new Response(html, {
    status,
    headers: { "Content-Type": "text/html; charset=utf-8" },
  });
}

export async function GET(req: NextRequest) {
  const params = new URLSearchParams(req.nextUrl.searchParams);
  const path = targetPath(params.get("target") ?? "");
  if (!path) return failed(404, "Data download tidak dikenal.");
  params.delete("target");
  // Template pemeriksaan manifest: kolom FILES berisi link ke web ini
  if (path === "/icda/v1/flight/manifest-check/template") {
    const host =
      req.headers.get("x-forwarded-host")?.split(",")[0].trim() ||
      req.headers.get("host") ||
      "";
    const proto =
      req.headers.get("x-forwarded-proto")?.split(",")[0].trim() ||
      req.nextUrl.protocol.replace(":", "");
    if (host) params.set("link_base", `${proto}://${host}`);
  }

  const token = await getAccessToken();
  if (!token) return failed(401, "Sesi berakhir, silakan login ulang.");

  const query = params.toString();
  let res: Response;
  try {
    res = await fetch(`${backendDomain}${path}${query ? `?${query}` : ""}`, {
      headers: {
        "X-Internal-Api-Key": process.env.INTERNAL_API_KEY ?? "",
        Authorization: `Bearer ${token}`,
        // IP asli user untuk activity log
        "X-Forwarded-For":
          req.headers.get("x-forwarded-for")?.split(",")[0].trim() ||
          req.headers.get("x-real-ip") ||
          "",
      },
      cache: "no-store",
      signal: req.signal,
    });
  } catch {
    return failed(502, "Tidak dapat terhubung ke server.");
  }

  const type = res.headers.get("content-type") ?? "";
  if (!res.ok || !type.startsWith("text/csv") || !res.body) {
    const data = (await res.json().catch(() => ({}))) as { error?: string };
    const message =
      res.status === 403
        ? "Anda tidak punya akses download data ini."
        : (data.error ?? "Terjadi kesalahan saat menyiapkan file.");
    return failed(res.ok ? 500 : res.status, message);
  }

  return new Response(res.body, {
    status: 200,
    headers: {
      "Content-Type": type,
      "Content-Disposition":
        res.headers.get("content-disposition") ??
        'attachment; filename="data.csv"',
      "Cache-Control": "no-store",
      "X-Content-Type-Options": "nosniff",
    },
  });
}
