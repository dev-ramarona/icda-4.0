import { NextRequest } from "next/server";
import { getAccessToken } from "@/lib/session";

// File bukti pemeriksaan manifest (GridFS di backend): diteruskan (stream)
// dari backend dengan token user. Backend memeriksa akses kasusnya. Link ini
// juga dipakai kolom FILES di CSV template, jadi hanya bisa dibuka user yang
// login dan boleh melihat kasus itu.
const backendHost = process.env.BACKEND_DOMAIN ?? "localhost";
const backendDomain = `http://${backendHost}:${process.env.BACKEND_PORT || "8083"}`;

function failed(status: number, message: string) {
  const safe = message.replace(/[<>&"]/g, "");
  const html = `<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>File tidak tersedia</title></head>
<body style="font-family:system-ui,sans-serif;background:#f1f5f9;color:#0f172a;display:flex;min-height:100vh;align-items:center;justify-content:center;margin:0;padding:16px">
<div style="background:#fff;border-radius:12px;padding:24px;max-width:420px;box-shadow:0 1px 3px #0002">
<h1 style="font-size:18px;margin:0 0 8px">File tidak tersedia</h1>
<p style="margin:0;color:#475569">${safe}</p></div></body></html>`;
  return new Response(html, {
    status,
    headers: { "Content-Type": "text/html; charset=utf-8" },
  });
}

export async function GET(
  req: NextRequest,
  ctx: { params: Promise<{ id: string }> },
) {
  const { id } = await ctx.params;
  if (!/^[a-f0-9]{24}$/.test(id)) return failed(404, "File tidak dikenal.");
  const token = await getAccessToken();
  if (!token) return failed(401, "Sesi berakhir, silakan login ulang.");

  const tab = req.nextUrl.searchParams.get("tab") || "SURCHARGE";
  let res: Response;
  try {
    res = await fetch(
      `${backendDomain}/icda/v1/flight/manifest-check/file/${id}?tab=${encodeURIComponent(tab)}`,
      {
        headers: {
          "X-Internal-Api-Key": process.env.INTERNAL_API_KEY ?? "",
          Authorization: `Bearer ${token}`,
          "X-Forwarded-For":
            req.headers.get("x-forwarded-for")?.split(",")[0].trim() ||
            req.headers.get("x-real-ip") ||
            "",
        },
        cache: "no-store",
        signal: req.signal,
      },
    );
  } catch {
    return failed(502, "Tidak dapat terhubung ke server.");
  }
  const type = res.headers.get("content-type") ?? "";
  if (!res.ok || !res.body || type.startsWith("application/json")) {
    const data = (await res.json().catch(() => ({}))) as { error?: string };
    return failed(
      res.ok ? 500 : res.status,
      res.status === 403
        ? "Anda tidak punya akses ke file ini."
        : (data.error ?? "File tidak dapat dibuka."),
    );
  }
  const headers: Record<string, string> = {
    "Content-Type": type || "application/octet-stream",
    "Content-Disposition":
      res.headers.get("content-disposition") ?? 'attachment; filename="file"',
    "Cache-Control": "private, no-store",
    "X-Content-Type-Options": "nosniff",
    "Content-Security-Policy":
      "sandbox; default-src 'none'; img-src 'self'; style-src 'unsafe-inline'",
  };
  const length = res.headers.get("content-length");
  if (length) headers["Content-Length"] = length;
  return new Response(res.body, { status: 200, headers });
}
