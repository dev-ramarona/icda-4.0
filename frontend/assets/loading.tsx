"use client";

// Skala lapisan (z-index) seluruh web, dari bawah ke atas:
//   konten / kolom tabel sticky  0-10
//   bar filter sticky            20   (AssetStickyBar)
//   popover / dropdown           30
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
