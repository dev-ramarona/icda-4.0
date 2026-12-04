"use client";

// Kartu pemilih halaman: setiap kartu = link ke satu halaman di modul
// (Users: accounts/roles/..., Master: tiap tabel). Kartu halaman yang
// sedang dibuka ditandai (latar putih, garis biru). Gaya sama dengan kartu
// KPI (ikon, chip status, angka besar, angka pendukung).

import { KpiStatus } from "@/lib/kpi";
import { LucideIcon } from "lucide-react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { ReactNode } from "react";
import { AssetFacts } from "./kpi";
import { AssetStatus } from "./status";

export type AssetPageCard = {
  href: string;
  exact?: boolean; // aktif hanya kalau path persis sama (halaman overview)
  title: string;
  icon: LucideIcon;
  value?: string; // angka besar
  note?: string; // keterangan singkat (kalau tanpa angka)
  status?: { status: KpiStatus; label: string };
  facts?: [string, string][]; // disembunyikan di mobile
  footer?: ReactNode; // mis. link "perlu perhatian"
};

// Grid genap: mobile 2 kolom, desktop satu baris (maks 5); lebih dari 5
// kartu memakai grid 3/5 kolom
const XL: Record<number, string> = {
  1: "xl:grid-cols-1",
  2: "xl:grid-cols-2",
  3: "xl:grid-cols-3",
  4: "xl:grid-cols-4",
  5: "xl:grid-cols-5",
};

export function AssetPageCards({
  cards,
  lead,
}: {
  cards: AssetPageCard[];
  // Kartu pertama = kartu utama: di mobile selebar 2 kolom kalau sisa
  // kartunya genap, supaya grid tetap rapi
  lead?: boolean;
}) {
  const path = usePathname();
  const many = cards.length > 5;
  const rest = lead ? cards.length - 1 : cards.length;
  const grid = many
    ? "grid-cols-2 md:grid-cols-3 xl:grid-cols-5"
    : cards.length === 1
      ? "grid-cols-1"
      : `grid-cols-2 ${XL[cards.length]}`;
  return (
    <nav aria-label="Pages" className={`grid gap-3 ${grid}`}>
      {cards.map((c, i) => {
        const active =
          path === c.href || (!c.exact && path.startsWith(`${c.href}/`));
        const wide =
          !many &&
          ((lead && i === 0 && rest % 2 === 0) ||
            (!lead && cards.length % 2 === 1 && i === cards.length - 1));
        return (
          <div
            key={c.href}
            className={`flex flex-col rounded-xl p-3 duration-200 ${wide ? "col-span-2 xl:col-span-1" : ""} ${
              active
                ? "bg-white ring-2 ring-sky-700"
                : "bg-slate-100 ring ring-white hover:bg-white/70"
            }`}
          >
            <Link
              href={c.href}
              aria-current={active ? "page" : undefined}
              className="flex flex-col gap-1.5 p-1 focus-visible:rounded-lg focus-visible:ring-2 focus-visible:ring-sky-500 focus-visible:outline-none"
            >
              <div className="flex items-start justify-between gap-2">
                <div className="flex min-w-0 items-center gap-1.5">
                  <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-sky-100 text-sky-800">
                    <c.icon className="h-4 w-4" />
                  </span>
                  <h3 className="truncate text-sm font-semibold text-slate-600">
                    {c.title}
                  </h3>
                </div>
                {c.status && (
                  <AssetStatus
                    status={c.status.status}
                    label={c.status.label}
                    size="xs"
                  />
                )}
              </div>
              {c.value !== undefined && (
                <p className="text-2xl leading-tight font-semibold tracking-tight text-slate-900 tabular-nums">
                  {c.value}
                </p>
              )}
              {c.note && (
                <p className="line-clamp-2 text-xs text-slate-500">{c.note}</p>
              )}
              {c.facts && (
                <div className="hidden sm:block">
                  <AssetFacts rows={c.facts} />
                </div>
              )}
            </Link>
            {c.footer && <div className="mt-auto pt-2">{c.footer}</div>}
          </div>
        );
      })}
    </nav>
  );
}
