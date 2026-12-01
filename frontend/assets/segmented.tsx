"use client";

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
      className={`flex flex-wrap justify-center gap-0.5 rounded-lg bg-white p-0.5 ring-1 ring-slate-200 ${waiting ? "opacity-60" : ""}`}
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
          className={`cursor-pointer rounded-md px-2.5 py-1 text-xs font-semibold whitespace-nowrap duration-200 ${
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
