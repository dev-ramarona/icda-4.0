"use client";

// Header halaman: breadcrumb (bisa diklik), ikon menu, judul, deskripsi
// satu kalimat, dan slot kanan untuk kontrol halaman (mis. Ticket | Cargo).
// Saat di-scroll, pil kecil menempel di tengah atas (ikon + breadcrumb),
// bisa diklik untuk kembali ke atas. Pil sengaja tidak selebar layar
// supaya tidak menabrak tombol logo navbar di kiri atas.
//
// subs: untuk layout yang membungkus beberapa sub halaman (Users, Master).
// Segmen URL setelah base dipetakan ke judul & deskripsi sub halaman.

import { ChevronRight, KeyRound, LayoutGrid, LucideIcon } from "lucide-react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { ReactNode, useEffect, useState } from "react";
import { AssetIconMenu } from "./icon";

export type HeaderCrumb = { label: string; href?: string };
export type HeaderSub = { title: string; desc: string };

const ICONS: Record<string, LucideIcon> = {
  ...AssetIconMenu,
  home: LayoutGrid,
  password: KeyRound,
};

// Tampil setelah header utama lewat dari layar
const STICKY_AFTER = 96;
// Tinggi bar menempel = h-7 (28px). Elemen sticky lain (mis. filter bar
// flight, top-7) menempel tepat di bawahnya, jadi jangan diubah sendiri.

export default function AssetHeader({
  title,
  desc,
  icon,
  crumbs = [],
  subs,
  right,
}: {
  title: string;
  desc: string;
  icon?: string;
  crumbs?: HeaderCrumb[]; // tanpa "Home" (selalu ditambahkan)
  subs?: { base: string; pages: Record<string, HeaderSub> };
  right?: ReactNode;
}) {
  const path = usePathname();
  const [stuck, stuckSet] = useState(false);
  useEffect(() => {
    const onScroll = () => stuckSet(window.scrollY > STICKY_AFTER);
    onScroll();
    window.addEventListener("scroll", onScroll, { passive: true });
    return () => window.removeEventListener("scroll", onScroll);
  }, []);

  // Sub halaman aktif (mis. /private/user/roles -> Roles)
  const seg =
    subs && path.startsWith(subs.base + "/")
      ? path.slice(subs.base.length + 1).split("/")[0]
      : "";
  const sub = seg ? subs?.pages[seg] : undefined;
  const trail: HeaderCrumb[] = [
    { label: "Home", href: "/private" },
    ...crumbs.map((c, i) =>
      // Crumb terakhir layout jadi link kalau sedang di sub halaman
      sub && i === crumbs.length - 1 ? { ...c, href: subs!.base } : c,
    ),
    ...(sub ? [{ label: sub.title }] : []),
  ];
  const heading = sub?.title ?? title;
  const text = sub?.desc ?? desc;
  const Icon = icon ? ICONS[icon] : undefined;

  return (
    <>
      <header className="w-full px-3 pt-16 pb-3 md:pt-8">
        <Crumbs trail={trail} />
        <div className="mt-2 flex flex-wrap items-center gap-x-3 gap-y-3">
          {Icon && (
            <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-sky-200 text-sky-800 ring ring-white">
              <Icon className="h-6 w-6" aria-hidden="true" />
            </div>
          )}
          <div className="min-w-0 flex-1">
            <h1 className="text-2xl leading-tight font-bold text-slate-800">
              {heading}
            </h1>
            <p className="pt-0.5 text-sm text-slate-500">{text}</p>
          </div>
          {right && <div className="w-full md:w-auto">{right}</div>}
        </div>
      </header>

      {/* Bar menempel saat scroll */}
      <button
        type="button"
        onClick={() => window.scrollTo({ top: 0, behavior: "smooth" })}
        aria-hidden={!stuck}
        tabIndex={stuck ? 0 : -1}
        title="Back to top"
        className={`fixed top-0 left-1/2 z-40 flex h-7 max-w-[calc(100vw-8rem)] -translate-x-1/2 cursor-pointer items-center gap-1.5 rounded-b-xl bg-white/85 px-3 text-left shadow-md ring-1 shadow-slate-300/50 ring-slate-200 backdrop-blur-md duration-300 hover:bg-white ${
          stuck
            ? "translate-y-0 opacity-100"
            : "pointer-events-none -translate-y-full opacity-0"
        }`}
      >
        {Icon && (
          <Icon className="h-4 w-4 shrink-0 text-sky-800" aria-hidden="true" />
        )}
        <span className="truncate text-xs text-slate-500">
          {trail.slice(1, -1).map((c) => (
            <span key={c.label}>
              {c.label}
              <ChevronRight className="mx-0.5 inline h-3 w-3" />
            </span>
          ))}
          <span className="font-semibold text-slate-800">
            {trail[trail.length - 1].label}
          </span>
        </span>
      </button>
    </>
  );
}

function Crumbs({ trail }: { trail: HeaderCrumb[] }) {
  return (
    <nav aria-label="Breadcrumb">
      <ol className="flex flex-wrap items-center gap-1 text-xs text-slate-500">
        {trail.map((c, i) => {
          const last = i === trail.length - 1;
          return (
            <li key={`${c.label}-${i}`} className="flex items-center gap-1">
              {i > 0 && (
                <ChevronRight
                  className="h-3 w-3 text-slate-400"
                  aria-hidden="true"
                />
              )}
              {c.href && !last ? (
                <Link
                  href={c.href}
                  className="rounded px-0.5 hover:text-sky-800 hover:underline"
                >
                  {c.label}
                </Link>
              ) : (
                <span
                  aria-current={last ? "page" : undefined}
                  className={last ? "font-semibold text-slate-700" : ""}
                >
                  {c.label}
                </span>
              )}
            </li>
          );
        })}
      </ol>
    </nav>
  );
}
