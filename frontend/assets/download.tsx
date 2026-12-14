"use client";

import { FileDown, LoaderCircle } from "lucide-react";
import { useState } from "react";
import AssetButton from "./button";

// Tombol download CSV. File dialirkan dari /private/download (stream),
// jadi browser langsung menyimpan tanpa meninggalkan halaman.
// params = filter yang sedang dipakai tabel (nilai kosong dibuang).
export function AssetDownload({
  target,
  params = {},
  // Lebar harus tetap: isi AssetButton absolute, jadi padding saja = lebar 0
  className = "h-9 w-20",
  disabled,
}: {
  target: string;
  params?: Record<string, string | number | null | undefined>;
  className?: string;
  disabled?: boolean;
}) {
  const [busy, busySet] = useState(false);

  const funcDownload = () => {
    const search = new URLSearchParams({ target });
    Object.entries(params).forEach(([key, value]) => {
      if (value !== undefined && value !== null && value !== "")
        search.set(key, String(value));
    });
    busySet(true);
    // Link biasa (bukan router): respons berupa lampiran, halaman tidak berpindah
    const link = document.createElement("a");
    link.href = `/private/download?${search.toString()}`;
    link.download = ""; // file, bukan pindah halaman
    link.rel = "noopener";
    document.body.appendChild(link);
    link.click();
    link.remove();
    // Tidak ada event "selesai" untuk download browser; cegah klik ganda sebentar
    setTimeout(() => busySet(false), 1500);
  };

  return (
    <AssetButton
      className={className}
      color="dark"
      active="pasive"
      type="button"
      disabled={disabled || busy}
      action={funcDownload}
    >
      <div
        className="flex items-center gap-1 font-semibold text-white"
        title="Download semua baris sesuai filter (CSV)"
      >
        {busy ? (
          <LoaderCircle className="h-4 animate-spin" strokeWidth="2.5" />
        ) : (
          <FileDown className="h-4" strokeWidth="2.5" />
        )}
        CSV
      </div>
    </AssetButton>
  );
}
