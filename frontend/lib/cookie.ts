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

// ------------------------------------------------------------
// Access token dipecah ke beberapa cookie.
//
// JWT membawa semua permit, format, dan menu role. Role besar
// (60+ permit) membuat token lebih dari 4096 byte, batas satu cookie
// di browser. Cookie yang terlalu besar dibuang diam-diam oleh browser
// sehingga user gagal masuk ("This page couldn't load").
// Jadi token disimpan sebagai access_token, access_token_1, ...
// lalu digabung lagi saat dibaca.
// ------------------------------------------------------------
export const ACCESS_COOKIE = "access_token";
const CHUNK_SIZE = 3800; // sisakan ruang untuk nama & atribut cookie
const CHUNK_MAX = 10; // batas atas: ~38 KB token

const chunkName = (i: number) =>
  i === 0 ? ACCESS_COOKIE : `${ACCESS_COOKIE}_${i}`;

// Pecah token menjadi pasangan nama/nilai cookie
export function accessCookieChunks(token: string) {
  const chunks: { name: string; value: string }[] = [];
  for (let i = 0; i * CHUNK_SIZE < token.length && i < CHUNK_MAX; i++)
    chunks.push({
      name: chunkName(i),
      value: token.slice(i * CHUNK_SIZE, (i + 1) * CHUNK_SIZE),
    });
  return chunks;
}

// Nama cookie potongan yang tidak terpakai lagi (sisa token lama yang lebih besar)
export function accessCookieStale(used: number) {
  const names: string[] = [];
  for (let i = Math.max(used, 1); i < CHUNK_MAX; i++) names.push(chunkName(i));
  return names;
}

// Gabungkan kembali potongan token (berhenti di potongan pertama yang tidak ada)
export function readAccessCookie(get: (name: string) => string | undefined) {
  let token = "";
  for (let i = 0; i < CHUNK_MAX; i++) {
    const part = get(chunkName(i));
    if (!part) break;
    token += part;
  }
  return token;
}
