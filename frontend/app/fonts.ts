import { Geist, Geist_Mono, Poppins } from "next/font/google";

// Hanya font yang dipakai (app/layout.tsx). Font Google diunduh saat build:
// jangan menambah font yang tidak dipakai, karena tiap font ikut diunduh dan
// bisa menggagalkan build di server (mis. Roboto Mono: URL /l/font?kit=…
// tidak bisa diproses Turbopack).

export const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
});

export const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

export const poppins = Poppins({
  weight: ["100", "200", "300", "400", "500", "600", "700", "800", "900"],
  variable: "--font-poppins",
  subsets: ["latin"],
});
