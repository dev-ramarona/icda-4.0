"use client";

import Link from "next/link";
import { HandleQueryReplace } from "@/lib/query";

// Labelled option buttons bound to a URL query key
export default function AssetSegmented({
  queryKey,
  value,
  options,
  ariaLabel,
  resetQuery,
}: {
  queryKey: string;
  value: string;
  options: { value: string; label: string }[];
  ariaLabel: string;
  // Query lain yang ikut di-reset saat pilihan berubah (mis. halaman)
  resetQuery?: Record<string, string | null>;
}) {
  const [queryReplace, waiting] = HandleQueryReplace();
  return (
    <div
      className={`flex min-h-9 flex-wrap items-stretch justify-center gap-0.5 rounded-lg bg-white p-0.5 ring-1 ring-slate-200 ${waiting ? "opacity-60" : ""}`}
      role="tablist"
      aria-label={ariaLabel}
    >
      {options.map((opt) => (
        <button
          key={opt.value}
          type="button"
          role="tab"
          aria-selected={opt.value === value}
          onClick={() =>
            opt.value !== value &&
            queryReplace({ ...resetQuery, [queryKey]: opt.value })
          }
          className={`flex cursor-pointer items-center rounded-md px-2.5 text-xs font-semibold whitespace-nowrap duration-200 ${
            opt.value === value
              ? "bg-sky-800 text-white"
              : "text-slate-600 hover:bg-slate-100"
          }`}
        >
          {opt.label}
        </button>
      ))}
    </div>
  );
}

// Navigasi link bergaya segmented (pindah halaman / lompat ke bagian)
export function AssetLinkSegment({
  items,
  active,
  ariaLabel,
}: {
  items: { href: string; label: string; key: string }[];
  active?: string;
  ariaLabel: string;
}) {
  return (
    <nav
      className="mx-auto flex w-fit flex-wrap justify-center gap-0.5 rounded-lg bg-white p-0.5 ring-1 ring-slate-200"
      aria-label={ariaLabel}
    >
      {items.map((i) => (
        <Link
          key={i.key}
          href={i.href}
          aria-current={i.key === active ? "page" : undefined}
          className={`rounded-md px-3 py-1.5 text-xs font-semibold whitespace-nowrap duration-200 ${
            i.key === active
              ? "bg-sky-800 text-white"
              : "text-slate-600 hover:bg-slate-100"
          }`}
        >
          {i.label}
        </Link>
      ))}
    </nav>
  );
}
