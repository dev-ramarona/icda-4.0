"use client";

// Upload CSV master (Charter, Join Flight): download template, pilih file,
// preview (baris baru / diubah / sama / ditolak), lalu simpan. Simpan hanya
// bisa kalau tidak ada baris yang ditolak. Butuh permit CREATE dan UPDATE.

import { AssetLoadingMini } from "@/assets/loading";
import { AssetPanel } from "@/assets/panel";
import { AssetDataTable } from "@/assets/table";
import { FileDown, FileUp, Save, X } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { ActionMasterUpload } from "../handlers/action";
import {
  masterDateOrder,
  masterTableType,
  masterUploadType,
} from "../models/model";

const ORDER_LABEL: Record<masterDateOrder, string> = {
  auto: "Auto detect",
  dmy: "Day / Month / Year (13/12/2026)",
  mdy: "Month / Day / Year (12/13/2026)",
};

const nf = new Intl.NumberFormat("en-US");
const BTN =
  "inline-flex h-9 cursor-pointer items-center justify-center gap-1.5 rounded-lg px-3 text-xs font-semibold whitespace-nowrap duration-200 disabled:cursor-not-allowed disabled:opacity-50 md:h-8";
const BTN_LIGHT = `${BTN} bg-white text-slate-700 ring-1 ring-slate-200 enabled:hover:bg-slate-50`;
const BTN_DARK = `${BTN} bg-sky-800 text-white enabled:hover:bg-sky-700`;

// Tombol di toolbar: Template (download) + buka/tutup panel upload
export function UploadButtons({
  sub,
  open,
  onToggle,
}: {
  sub: string;
  open: boolean;
  onToggle: () => void;
}) {
  return (
    <>
      <a
        href={`/private/download?target=master-template-${sub}`}
        download
        className={`${BTN_LIGHT} hover:bg-slate-50`}
        title="CSV with the column headers and one example row"
      >
        <FileDown className="h-4 w-4" /> Template
      </a>
      <button
        type="button"
        className={open ? BTN_DARK : BTN_LIGHT}
        onClick={onToggle}
        aria-expanded={open}
      >
        <FileUp className="h-4 w-4" /> Upload CSV
      </button>
    </>
  );
}

export function UploadPanel({
  table,
  onClose,
}: {
  table: masterTableType;
  onClose: () => void;
}) {
  const router = useRouter();
  const [file, fileSet] = useState<File | null>(null);
  const [busy, busySet] = useState(false);
  // Excel menyimpan tanggal sesuai pengaturan regional komputer user
  const [order, orderSet] = useState<masterDateOrder>("auto");
  const hasDate = table.fields.some(
    (f) => f.type === "date" && !f.virtual && (f.is_key || f.edit),
  );
  const [res, resSet] = useState<{ data?: masterUploadType; error?: string }>();
  const d = res?.data;
  const saved = !!d?.saved;
  const changes = d ? d.new + d.update : 0;
  const columns = table.fields
    .filter((f) => !f.virtual && (f.is_key || f.edit))
    .map((f) => f.label);

  const send = async (save: boolean) => {
    if (!file) return;
    busySet(true);
    const form = new FormData();
    form.set("file", file);
    const out = await ActionMasterUpload(table.sub, form, save, order);
    busySet(false);
    resSet(out);
    if (save && out.data?.saved) router.refresh();
  };

  const cell = (v: string | number) => (
    <span className="text-xs whitespace-nowrap">{v}</span>
  );

  return (
    <AssetPanel
      title={`Upload CSV · ${table.title}`}
      note={`1. Download the template. 2. Fill one row per ${table.title.toLowerCase()} with the columns ${columns.join(", ")}. 3. Upload, check the preview (dates are shown as 13 Dec 2026), then save. Rows with the same key replace the saved values.`}
      action={
        <button type="button" onClick={onClose} className={BTN_LIGHT}>
          <X className="h-3.5 w-3.5" /> Close
        </button>
      }
    >
      <div className="relative flex flex-col gap-3">
        <AssetLoadingMini show={busy} size="sm" />
        {table.sync_note && (
          <p className="rounded-lg bg-sky-50 px-2.5 py-2 text-xs text-sky-900 ring-1 ring-sky-200">
            {table.sync_note}
          </p>
        )}
        <div className="flex flex-wrap items-center gap-2">
          <input
            type="file"
            accept=".csv,text/csv"
            className="sr-only"
            id={`master-upload-${table.sub}`}
            onChange={(e) => {
              fileSet(e.target.files?.[0] ?? null);
              resSet(undefined);
              e.target.value = "";
            }}
          />
          <label htmlFor={`master-upload-${table.sub}`} className={BTN_LIGHT}>
            <FileUp className="h-4 w-4" />
            {file ? "Change file" : "Choose CSV file"}
          </label>
          <span className="text-xs text-slate-600">
            {file ? file.name : "No file chosen (CSV, up to 5 MB)"}
          </span>
          {hasDate && (
            <label className="flex h-9 items-center gap-2 rounded-lg bg-white px-3 text-xs font-semibold text-slate-500 ring-1 ring-slate-200 md:h-8">
              Date order
              <select
                value={order}
                onChange={(e) => {
                  orderSet(e.target.value as masterDateOrder);
                  resSet(undefined);
                }}
                className="cursor-pointer bg-transparent text-xs font-medium text-slate-700 outline-none"
              >
                {(["auto", "dmy", "mdy"] as const).map((o) => (
                  <option key={o} value={o}>
                    {ORDER_LABEL[o]}
                  </option>
                ))}
              </select>
            </label>
          )}
          <button
            type="button"
            className={BTN_LIGHT}
            disabled={!file || busy}
            onClick={() => send(false)}
          >
            Preview
          </button>
          <button
            type="button"
            className={BTN_DARK}
            disabled={!file || busy || !d || saved || d.rejected > 0}
            onClick={() => send(true)}
            title={
              !d
                ? "Preview the file first"
                : d.rejected > 0
                  ? "Fix the rejected rows first"
                  : undefined
            }
          >
            <Save className="h-4 w-4" />
            {d && !saved ? `Save ${nf.format(changes)} changes` : "Save"}
          </button>
        </div>

        {res?.error && (
          <p role="alert" className="text-sm text-red-700">
            {res.error}
          </p>
        )}
        {d && (
          <div
            role="status"
            className={`rounded-xl p-3 text-sm ring-1 ${
              saved
                ? "bg-green-50 text-green-900 ring-green-200"
                : d.rejected > 0
                  ? "bg-red-50 text-red-900 ring-red-200"
                  : "bg-slate-50 text-slate-700 ring-slate-200"
            }`}
          >
            {saved ? "Saved: " : "Preview: "}
            {nf.format(d.new)} new · {nf.format(d.update)} updated ·{" "}
            {nf.format(d.same)} unchanged, from {nf.format(d.rows)} rows
            {d.rejected > 0 && (
              <b> · {nf.format(d.rejected)} rejected, nothing is saved</b>
            )}
            {saved && table.sync_note && (
              <> · {nf.format(d.synced)} passenger rows updated</>
            )}
            {d.date_order && (
              <span className="block text-xs opacity-80">
                Dates read as {ORDER_LABEL[d.date_order]}. Check the dates
                below; if they are wrong, change Date order and preview again.
              </span>
            )}
          </div>
        )}

        {d && d.errors.length > 0 && (
          <AssetDataTable
            rows={d.errors}
            rowKey={(r, i) => `${r.line}-${i}`}
            height="max-h-80"
            cards={false}
            columns={[
              {
                key: "line",
                title: "Line",
                align: "right",
                render: (r) => cell(r.line),
              },
              { key: "key", title: "Row", render: (r) => cell(r.key) },
              {
                key: "reason",
                title: "Why rejected",
                render: (r) => (
                  <span className="text-xs text-red-800">{r.reason}</span>
                ),
              },
            ]}
          />
        )}

        {d && !saved && d.changes.length > 0 && (
          <AssetDataTable
            rows={d.changes}
            rowKey={(r, i) => `${r.line}-${i}`}
            height="max-h-80"
            cards={false}
            columns={[
              {
                key: "line",
                title: "Line",
                align: "right",
                render: (r) => cell(r.line),
              },
              {
                key: "action",
                title: "Change",
                render: (r) => (
                  <span
                    className={`rounded-md px-1.5 py-0.5 text-[0.625rem] font-semibold ring-1 ${
                      r.action === "new"
                        ? "bg-emerald-50 text-emerald-800 ring-emerald-200"
                        : "bg-amber-50 text-amber-800 ring-amber-200"
                    }`}
                  >
                    {r.action === "new" ? "New" : "Update"}
                  </span>
                ),
              },
              { key: "key", title: "Key", render: (r) => cell(r.key) },
              {
                key: "values",
                title: "Values (new)",
                render: (r) => (
                  <span className="text-xs text-slate-700">
                    {Object.entries(r.values)
                      .map(([k, v]) => `${k}: ${v}`)
                      .join(" · ")}
                  </span>
                ),
              },
            ]}
          />
        )}
      </div>
    </AssetPanel>
  );
}
