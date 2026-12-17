"use client";

// Skala lapisan (z-index) seluruh web, dari bawah ke atas:
//   konten / kolom tabel sticky  0-10
//   popover / dropdown, loader section 30
//   bar filter sticky            35   (AssetStickyBar, di atas semua isi)
//   pil header saat scroll       40
//   loader halaman               45   (AssetLoading, dirender ke <body>)
//   navbar                       50
//   dialog / drawer / form modal 60
// Loader dirender lewat portal ke <body>: kalau di dalam kontainer yang
// diredupkan (opacity) z-index-nya terkurung dan bisa tertutup elemen lain.

import AssetButton from "@/assets/button";
import { AssetPortal } from "@/assets/portal";

function Dots() {
  const items = ["dark", "danger", "dark"] as const;
  return items.map((color, i) => (
    <div key={i} className="wave" style={{ animationDelay: `${-i * 0.2}s` }}>
      <AssetButton className="aspect-square w-10" color={color} />
    </div>
  ));
}

// Loader tengah layar. Tidak menangkap klik: bagian yang sedang dimuat
// diredupkan + pointer-events-none oleh pemanggil, kontrol lain tetap bisa
// dipakai (mis. ganti filter lagi).
export function AssetLoading({
  show,
  size,
}: {
  show: boolean;
  size?: "sm" | "md" | "lg";
}) {
  const sizeClass =
    size === "sm" ? "scale-75" : size === "md" ? "scale-100" : "scale-125";
  return (
    <AssetPortal>
      <div
        role="status"
        aria-live="polite"
        aria-hidden={!show}
        className={`pointer-events-none fixed inset-0 z-45 flex items-center justify-center gap-2 overflow-hidden duration-300 ease-in-out select-none ${
          show ? "opacity-100" : "opacity-0"
        } ${sizeClass}`}
      >
        <Dots />
        {show && <span className="sr-only">Loading</span>}
      </div>
    </AssetPortal>
  );
}

// Loader di dalam satu kotak (parent harus relative)
export function AssetLoadingMini({
  show,
  size,
}: {
  show: boolean;
  size?: "sm" | "md" | "lg";
}) {
  const sizeClass = size === "sm" ? "scale-75" : "scale-100";
  return (
    <div
      aria-hidden={!show}
      className={`pointer-events-none absolute inset-0 z-30 flex items-center justify-center gap-2 overflow-hidden duration-300 ease-in-out select-none ${
        show ? "opacity-100" : "opacity-0"
      } ${sizeClass}`}
    >
      <Dots />
    </div>
  );
}

// Bagian yang sedang dimuat: diburamkan + tidak bisa diklik, loader di
// tengah layar (di luar bagian yang diburamkan). Dipakai untuk filter,
// pagination, dan pindah halaman (AssetRouteBusy) supaya tampilannya sama.
export function AssetBusy({
  busy,
  children,
  className = "",
}: {
  busy: boolean;
  children: React.ReactNode;
  className?: string;
}) {
  return (
    <>
      <AssetLoading show={busy} size="sm" />
      <div
        aria-busy={busy}
        className={`duration-200 ${busy ? "pointer-events-none opacity-60 blur-[2px] select-none" : ""} ${className}`}
      >
        {children}
      </div>
    </>
  );
}

// Indikator loading milik satu bagian halaman: titik animasi + teks di
// bagian itu sendiri (bukan di tengah layar), supaya jelas bagian mana
// yang sedang jalan. Dipakai skeleton <Suspense> dan muat ulang per bagian.
export function AssetSectionLoader({ text }: { text: string }) {
  return (
    <div
      role="status"
      aria-live="polite"
      className="flex flex-col items-center gap-1 select-none"
    >
      <div className="flex scale-75 items-center gap-2">
        <Dots />
      </div>
      <span className="text-xs font-semibold text-slate-600">{text}</span>
    </div>
  );
}

// Bagian yang sedang dimuat ulang: isi diredupkan + tidak bisa diklik,
// loader tampil di atas bagian itu (dekat atas, tetap terlihat walau
// tabelnya panjang).
export function AssetSectionBusy({
  busy,
  text = "Loading…",
  children,
  className = "",
}: {
  busy: boolean;
  text?: string;
  children: React.ReactNode;
  className?: string;
}) {
  return (
    <div className="relative" aria-busy={busy}>
      <div
        className={`duration-200 ${busy ? "pointer-events-none opacity-50 blur-[1px] select-none" : ""} ${className}`}
      >
        {children}
      </div>
      {busy && (
        <div className="pointer-events-none absolute inset-0 z-30 flex justify-center pt-10">
          <div className="sticky top-1/3 h-fit">
            <AssetSectionLoader text={text} />
          </div>
        </div>
      )}
    </div>
  );
}
