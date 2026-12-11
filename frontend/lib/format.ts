export function LibFormatNumberToDate(date: number) {
  const str = String(date);
  return `20${str.slice(0, 2)}-${str.slice(2, 4)}-${str.slice(4, 6)}`;
}

export function LibFormatNumber(
  value: number | string,
  digit: number = 2,
): string {
  const number = Number(value);
  if (!Number.isFinite(number)) return "0";
  const abs = Math.abs(number);
  const sign = number < 0 ? "-" : "";
  if (abs >= 1_000_000_000) {
    return `${sign}${(abs / 1_000_000_000).toFixed(digit)}B`;
  } else if (abs >= 1_000_000) {
    return `${sign}${(abs / 1_000_000).toFixed(digit)}M`;
  }
  return new Intl.NumberFormat("id-ID", {
    maximumFractionDigits: 0,
  }).format(number);
}

export function LibFormatPercent(
  value: number | string,
  digit: number = 2,
): string {
  const number = Number(value);
  if (!Number.isFinite(number)) return "0%";
  return `${new Intl.NumberFormat("id-ID", {
    minimumFractionDigits: digit,
    maximumFractionDigits: digit,
  }).format(number)}%`;
}

// export function LibFormatRphcph(rph: number, rph: number): string {
//   const number = Number(value);
//   if (!Number.isFinite(number)) return "0";
//   return new Intl.NumberFormat("id-ID", {
//     maximumFractionDigits: 0,
//   }).format(number);
// }

// Karakter yang boleh diketik di form akses, sama dengan validasi backend
// (handler_user.go). Huruf otomatis jadi besar lewat toAccessKey.
// Key role/format/permit: RLE:MANIFEST-MASTER:ALL:DOWNLOAD:ALL
export const STRIP_ACCESS_KEY = /[^A-Za-z0-9:-]/g;
// Nama format / segmen key role: huruf, angka, "-" (mis. FAREBASE-TAXES)
export const STRIP_ACCESS_NAME = /[^A-Za-z0-9-]/g;
// Segmen module / action permit: huruf & angka saja
export const STRIP_ACCESS_SEGMENT = /[^A-Za-z0-9]/g;
// Endpoint backend: /icda/v1/flight/manifest/check/file/:id (huruf kecil)
export const STRIP_ENDPOINT = /[^A-Za-z0-9/_:-]/g;
export const toAccessKey = (s: string) => s.toUpperCase();
export const toEndpoint = (s: string) => s.toLowerCase();

// Teks bebas (title, description, nama lengkap): semua karakter boleh
// (tanda baca, + · ( ) , ' dsb.) kecuali < > dan karakter kontrol
export const STRIP_FREE_TEXT = /[<>\p{Cc}]/gu;
