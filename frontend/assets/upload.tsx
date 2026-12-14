"use client";

// Panel upload CSV bersama (Master Charter / Join Flight, perbaikan data
// Error, sheet Surcharge). Alurnya selalu sama: langkah bernomor -> pilih
// file -> Preview -> cek ringkasan, baris ditolak, nilai tidak wajar ->
// Save. Bagian yang khas per halaman (tabel perubahan, pilihan tambahan)
// dikirim lewat `controls` dan `describe().details`.

import { AlertTriangle, FileUp, Save, X } from "lucide-react";
import { ReactNode, useState, useTransition } from "react";
import { AssetLoadingMini } from "./loading";
import { AssetPanel } from "./panel";
import { AssetDataTable } from "./table";

export type UploadIssue = { line: number; key: string; reason: string };

// Hasil upload yang sudah diterjemahkan halaman pemanggil
export type UploadView = {
  saved: boolean;
  summary: ReactNode; // satu kalimat: berapa baru / diubah / sama
  changes: number; // baris yang akan disimpan (0 = tombol Save mati)
  saveLabel?: string; // mis. "Save 12 passengers"
  errors: UploadIssue[]; // baris ditolak (Save mati)
  rejected?: number; // total ditolak (bisa > errors yang dikirim)
  warnings?: UploadIssue[]; // nilai tidak wajar: harus dicentang dulu
  details?: ReactNode; // mis. tabel sebelum / sesudah
};

const nf = new Intl.NumberFormat("en-US");
const BTN =
  "inline-flex h-9 cursor-pointer items-center justify-center gap-1.5 rounded-lg px-3 text-xs font-semibold whitespace-nowrap duration-200 disabled:cursor-not-allowed disabled:opacity-50";
export const UPLOAD_BTN_LIGHT = `${BTN} bg-white text-slate-700 ring-1 ring-slate-200 enabled:hover:bg-slate-50`;
export const UPLOAD_BTN_DARK = `${BTN} bg-sky-800 text-white enabled:hover:bg-sky-700`;

export function AssetUploadPanel<T>({
  id,
  title,
  steps,
  info,
  controls,
  run,
  describe,
  onSaved,
  onClose,
  resetKey = "",
}: {
  id: string; // unik per halaman (id input file)
  title: string;
  steps: ReactNode[]; // langkah bernomor, singkat
  info?: ReactNode; // catatan penting (kotak biru), mis. efek ke data lain
  controls?: ReactNode; // pilihan tambahan di samping tombol (mis. Date order)
  run: (
    file: File,
    save: boolean,
    confirm: boolean,
  ) => Promise<{ data?: T; error?: string }>;
  describe: (data: T) => UploadView;
  onSaved?: () => void;
  onClose: () => void;
  // Berubah = hasil preview lama tidak berlaku lagi (file tetap dipilih)
  resetKey?: string;
}) {
  const [file, fileSet] = useState<File | null>(null);
  const [res, resSet] = useState<{ data?: T; error?: string }>();
  const [checked, checkedSet] = useState(false);
  const [busy, start] = useTransition();
  const [seenKey, seenKeySet] = useState(resetKey);
  if (seenKey !== resetKey) {
    seenKeySet(resetKey);
    resSet(undefined);
    checkedSet(false);
  }
  const view = res?.data ? describe(res.data) : null;
  const warnings = view?.warnings ?? [];
  const rejected = view ? (view.rejected ?? view.errors.length) : 0;

  const send = (save: boolean) => {
    if (!file) return;
    start(async () => {
      // Koneksi terputus (mis. load balancer menutup request yang lama)
      // = pesan di panel, bukan halaman error
      try {
        const out = await run(file, save, checked);
        resSet(out);
        if (save && out.data && describe(out.data).saved) onSaved?.();
      } catch {
        resSet({
          error: save
            ? "The connection was cut before the server answered. Check the data before saving again: it may already be saved."
            : "The connection was cut before the server answered. Try Preview again.",
        });
      }
    });
  };
  const blocked = !view
    ? "Preview the file first"
    : view.saved
      ? "Already saved"
      : rejected > 0
        ? "Fix the rejected rows in the file and upload again"
        : view.changes === 0
          ? "Nothing to save"
          : warnings.length > 0 && !checked
            ? "Check the unusual values and tick the box first"
            : "";

  const tone = !view
    ? ""
    : view.saved
      ? "bg-green-50 text-green-900 ring-green-200"
      : rejected > 0
        ? "bg-red-50 text-red-900 ring-red-200"
        : "bg-slate-50 text-slate-700 ring-slate-200";

  return (
    <AssetPanel
      title={title}
      action={
        <button type="button" onClick={onClose} className={UPLOAD_BTN_LIGHT}>
          <X className="h-3.5 w-3.5" /> Close
        </button>
      }
    >
      <div className="relative flex flex-col gap-3">
        <AssetLoadingMini show={busy} size="sm" />

        {/* Langkah */}
        <ol className="grid grid-cols-1 gap-2 md:grid-cols-3">
          {steps.map((s, i) => (
            <li
              key={i}
              className="flex items-start gap-2 rounded-lg bg-white p-2.5 text-xs text-slate-700 ring-1 ring-slate-200"
            >
              <span className="flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-sky-800 text-[0.6875rem] font-bold text-white">
                {i + 1}
              </span>
              <span>{s}</span>
            </li>
          ))}
        </ol>
        {info && (
          <p className="rounded-lg bg-sky-50 px-2.5 py-2 text-xs text-sky-900 ring-1 ring-sky-200">
            {info}
          </p>
        )}

        {/* File + aksi */}
        <div className="flex flex-wrap items-center gap-2">
          <input
            type="file"
            accept=".csv,text/csv"
            className="sr-only"
            id={`upload-${id}`}
            onChange={(e) => {
              fileSet(e.target.files?.[0] ?? null);
              resSet(undefined);
              checkedSet(false);
              e.target.value = "";
            }}
          />
          <label htmlFor={`upload-${id}`} className={UPLOAD_BTN_LIGHT}>
            <FileUp className="h-4 w-4" />
            {file ? "Change file" : "Choose CSV file"}
          </label>
          <span className="min-w-0 truncate text-xs text-slate-600">
            {file ? file.name : "No file chosen (CSV, up to 5 MB)"}
          </span>
          {controls}
          <span className="grow" />
          <button
            type="button"
            className={UPLOAD_BTN_LIGHT}
            disabled={!file || busy}
            onClick={() => send(false)}
          >
            Preview
          </button>
          <button
            type="button"
            className={UPLOAD_BTN_DARK}
            disabled={!file || busy || !!blocked}
            onClick={() => send(true)}
            title={blocked || undefined}
          >
            <Save className="h-4 w-4" />
            {view && !view.saved
              ? (view.saveLabel ?? `Save ${nf.format(view.changes)} changes`)
              : "Save"}
          </button>
        </div>
        {/* Alasan tombol Save mati, terlihat (bukan hanya tooltip) */}
        {file && view && blocked && !view.saved && (
          <p className="text-right text-xs text-slate-500">{blocked}.</p>
        )}

        {res?.error && (
          <p role="alert" className="text-sm text-red-700">
            {res.error}
          </p>
        )}
        {view && (
          <div
            role="status"
            className={`rounded-xl p-3 text-sm ring-1 ${tone}`}
          >
            {view.saved ? "Saved: " : "Preview: "}
            {view.summary}
            {rejected > 0 && (
              <b> · {nf.format(rejected)} rejected, nothing is saved</b>
            )}
          </div>
        )}

        {view && !view.saved && warnings.length > 0 && (
          <div className="flex flex-col gap-2 rounded-xl bg-amber-50 p-3 ring-1 ring-amber-300">
            <p className="flex items-center gap-1.5 text-sm font-semibold text-amber-950">
              <AlertTriangle className="h-4 w-4 text-amber-600" />
              {nf.format(warnings.length)} unusual values. Make sure they are
              right before saving.
            </p>
            <ul className="flex max-h-60 flex-col gap-1 overflow-auto text-xs text-amber-950">
              {warnings.map((w, i) => (
                <li key={`${w.line}-${i}`}>
                  <b>Line {w.line}</b> ·{" "}
                  <span className="text-amber-800">{w.key}</span> · {w.reason}
                </li>
              ))}
            </ul>
            <label className="flex w-fit cursor-pointer items-center gap-2 text-sm font-semibold text-amber-950">
              <input
                type="checkbox"
                className="h-4 w-4 cursor-pointer accent-amber-600"
                checked={checked}
                onChange={(e) => checkedSet(e.target.checked)}
              />
              I checked these values and they are correct
            </label>
          </div>
        )}

        {view && view.errors.length > 0 && (
          <>
            <AssetDataTable
              rows={view.errors}
              rowKey={(r, i) => `${r.line}-${i}`}
              height="max-h-80"
              cards={false}
              columns={[
                {
                  key: "line",
                  title: "Line",
                  align: "right",
                  render: (r) => <span className="text-xs">{r.line}</span>,
                },
                {
                  key: "key",
                  title: "Row",
                  render: (r) => (
                    <span className="text-xs whitespace-nowrap">{r.key}</span>
                  ),
                },
                {
                  key: "reason",
                  title: "Why rejected",
                  render: (r) => (
                    <span className="text-xs text-red-800">{r.reason}</span>
                  ),
                },
              ]}
            />
            {rejected > view.errors.length && (
              <p className="text-xs text-slate-500">
                Showing the first {nf.format(view.errors.length)} of{" "}
                {nf.format(rejected)} rejected rows.
              </p>
            )}
          </>
        )}

        {view?.details}
      </div>
    </AssetPanel>
  );
}
