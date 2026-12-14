"use client";

// Ringkasan pending error proses (paling bawah halaman Flight) untuk
// penanggung jawab error: jumlah per jenis error. Klik satu jenis -> halaman
// Process dengan Pending errors terfilter jenis itu (semua tanggal).
// Tiap halaman hanya divisinya: Revenue = Sales report, Manifest = Manifest
// (dan hanya kalau role menangani divisi itu: RUSTAM / MIDAR hanya Manifest).

import AssetLayoutGrid from "@/assets/layout";
import { fmtYymmdd } from "@/lib/kpi";
import { DIVISION, ERPART } from "@/lib/psglst";
import { ArrowRight } from "lucide-react";
import Link from "next/link";
import { useEffect, useState } from "react";
import { ActionIssueSummary } from "../../handlers/issues-action";
import { IssueDivision, IssueSummaries } from "../../models/issues";

const nf = new Intl.NumberFormat("en-US");
const PROCESS = "/private/process/psglst";

const href = (q: Record<string, string>) =>
  `${PROCESS}?${new URLSearchParams({ d: "all", ...q }).toString()}`;

export default function ErrorSummary({ page }: { page: IssueDivision }) {
  const [sum, sumSet] = useState<IssueSummaries>();

  useEffect(() => {
    let live = true;
    ActionIssueSummary().then((r) => {
      if (live && r.data) sumSet(r.data);
    });
    return () => {
      live = false;
    };
  }, []);

  // Hanya divisi halaman ini: Revenue = Sales report (flight hour, block
  // time, region, ...), Manifest = Manifest (Sabre, passenger list, ...)
  if (!sum || !sum.divisions.includes(page)) return null;
  const parts = sum.parts
    .filter((p) => p.division === page)
    .sort((a, b) => b.count - a.count);
  const total = parts.reduce((n, p) => n + p.count, 0);
  const division = DIVISION[page] ?? page;

  return (
    <AssetLayoutGrid label="Process errors">
      <div className="flex flex-col gap-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <p className="text-sm text-slate-600">
            {total > 0
              ? `${nf.format(total)} pending ${division} errors from the passenger list process. Choose one to see the flights and retry.`
              : `No pending ${division} errors from the passenger list process.`}
          </p>
          <Link
            href={href({ dv: page })}
            className="inline-flex h-9 items-center gap-1.5 rounded-lg bg-white px-3 text-xs font-semibold text-slate-700 ring-1 ring-slate-200 duration-200 hover:bg-slate-50"
          >
            Open Process page <ArrowRight className="h-3.5 w-3.5" />
          </Link>
        </div>
        {parts.length > 0 && (
          <ul className="grid grid-cols-1 gap-2 sm:grid-cols-2 lg:grid-cols-3">
            {parts.map((p) => (
              <li key={`${p.division}-${p.part}`}>
                <Link
                  href={href({ ep: p.part, dv: p.division })}
                  className="flex h-full items-center justify-between gap-3 rounded-xl bg-white p-3 ring-1 ring-slate-200 duration-200 hover:-translate-y-0.5 hover:shadow-md hover:ring-sky-300"
                >
                  <span className="flex min-w-0 flex-col">
                    <span className="truncate text-sm font-semibold text-slate-800">
                      {ERPART[p.part] ?? p.part}
                    </span>
                    <span className="text-xs text-slate-500">
                      latest {fmtYymmdd(p.latest)}
                    </span>
                  </span>
                  <span className="flex shrink-0 items-center gap-2">
                    <span className="text-xl font-semibold text-slate-900 tabular-nums">
                      {nf.format(p.count)}
                    </span>
                    <ArrowRight
                      className="h-4 w-4 text-slate-400"
                      aria-hidden="true"
                    />
                  </span>
                </Link>
              </li>
            ))}
          </ul>
        )}
      </div>
    </AssetLayoutGrid>
  );
}
