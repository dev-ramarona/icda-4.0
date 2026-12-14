"use client";

// Pindah halaman tanpa layar kosong: halaman lama tetap tampil (diburamkan,
// tidak bisa diklik) dengan loader sampai halaman baru siap.
//
// Cara kerja: navigasi Link di App Router adalah transition, jadi tanpa
// loading.tsx Next tetap menampilkan halaman lama sampai data halaman baru
// selesai. Komponen ini menandai "sedang pindah" saat link internal diklik
// dan melepasnya begitu URL (path + query) berubah. Dipasang sekali di
// layout private, berlaku untuk semua link (navbar, tab header, kartu, ...).

import { usePathname, useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";
import { AssetBusy } from "./loading";

// Batas aman: kalau URL tidak berubah (mis. navigasi dibatalkan), lepas sendiri
const MAX_WAIT_MS = 20_000;

// Link ke file (download CSV, lampiran) bukan pindah halaman: URL tidak
// berubah, jadi jangan diburamkan (dulu loader berputar sampai 20 detik)
const FILE_PATHS = ["/private/download", "/private/manifest-file"];

export function AssetRouteBusy({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const search = useSearchParams().toString();
  const url = `${pathname}?${search}`;
  const [pending, pendingSet] = useState(false);
  const [seen, seenSet] = useState(url);
  if (seen !== url) {
    seenSet(url);
    pendingSet(false);
  }

  useEffect(() => {
    const onClick = (e: MouseEvent) => {
      // Klik dari kode (mis. tombol download membuat link lalu mengkliknya)
      if (!e.isTrusted) return;
      if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey)
        return; // buka di tab baru dsb.
      const a = (e.target as Element | null)?.closest?.("a");
      if (!a || a.hasAttribute("download")) return;
      if (a.target && a.target !== "_self") return;
      const href = a.getAttribute("href");
      if (!href || href.startsWith("#")) return;
      const next = new URL(a.href, window.location.href);
      if (next.origin !== window.location.origin) return;
      if (FILE_PATHS.some((p) => next.pathname.startsWith(p))) return;
      if (
        next.pathname === window.location.pathname &&
        next.search === window.location.search
      )
        return; // halaman yang sama: tidak ada yang dimuat
      pendingSet(true);
    };
    document.addEventListener("click", onClick, true);
    return () => document.removeEventListener("click", onClick, true);
  }, []);

  useEffect(() => {
    if (!pending) return;
    const t = setTimeout(() => pendingSet(false), MAX_WAIT_MS);
    return () => clearTimeout(t);
  }, [pending]);

  return <AssetBusy busy={pending}>{children}</AssetBusy>;
}
