// Flag `secure` cookie sesi. Dipakai session.ts (server action) dan middleware.ts.
//
// Browser hanya menyimpan cookie `secure` kalau halaman dibuka lewat HTTPS
// (kecuali localhost). Aplikasi ini berjalan HTTP di belakang load balancer,
// jadi yang menentukan adalah protokol yang dilihat browser, yaitu header
// `x-forwarded-proto` dari load balancer, bukan NODE_ENV.
//
// COOKIE_SECURE=true / false di .env memaksa nilainya (abaikan header).
export function cookieSecure(forwardedProto: string | null | undefined) {
  const force = process.env.COOKIE_SECURE?.trim().toLowerCase();
  if (force === "true") return true;
  if (force === "false") return false;
  // "https" atau "https,http" (beberapa proxy berantai) -> ambil yang pertama
  return forwardedProto?.split(",")[0].trim().toLowerCase() === "https";
}
