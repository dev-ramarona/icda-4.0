"use client";

import { AssetFilterSelect } from "@/assets/select";
// Upload CSV master (Charter, Join Flight) dengan panel upload bersama
// (AssetUploadPanel): template, pilih file, preview, simpan. Butuh permit
// CREATE dan UPDATE. Pilihan tambahan: urutan hari/bulan tanggal di file.

import { AssetDataTable } from "@/assets/table";
import {
  AssetUploadPanel,
  UPLOAD_BTN_DARK,
  UPLOAD_BTN_LIGHT,
} from "@/assets/upload";
import { FileDown, FileUp } from "lucide-react";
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
        className={UPLOAD_BTN_LIGHT}
        title="CSV with the column headers and one example row"
      >
        <FileDown className="h-4 w-4" /> Template
      </a>
      <button
        type="button"
        className={open ? UPLOAD_BTN_DARK : UPLOAD_BTN_LIGHT}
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
  // Excel menyimpan tanggal sesuai pengaturan regional komputer user
  const [order, orderSet] = useState<masterDateOrder>("auto");
  const hasDate = table.fields.some(
    (f) => f.type === "date" && !f.virtual && (f.is_key || f.edit),
  );
  const columns = table.fields
    .filter((f) => !f.virtual && (f.is_key || f.edit))
    .map((f) => f.label);

  return (
    <AssetUploadPanel<masterUploadType>
      // Ganti urutan tanggal = preview lama tidak berlaku (file tetap)
      resetKey={order}
      id={`master-${table.sub}`}
      title={`Upload CSV · ${table.title}`}
      steps={[
        <>
          <b>Template</b> (button above): the column headers and one example
          row.
        </>,
        <>
          <b>Fill one row per {table.title.toLowerCase()}:</b>{" "}
          {columns.join(", ")}.
        </>,
        <>
          <b>Upload, check the preview, save.</b> Rows with the same key replace
          the saved values.
        </>,
      ]}
      info={table.sync_note}
      controls={
        hasDate && (
          <AssetFilterSelect
            label="Date order"
            value={order}
            onChange={(v) => orderSet(v as masterDateOrder)}
            options={(["auto", "dmy", "mdy"] as const).map(
              (o): [string, string] => [o, ORDER_LABEL[o]],
            )}
          />
        )
      }
      run={(file, save) => {
        const form = new FormData();
        form.set("file", file);
        return ActionMasterUpload(table.sub, form, save, order);
      }}
      onSaved={() => router.refresh()}
      onClose={onClose}
      describe={(d) => ({
        saved: d.saved,
        changes: d.new + d.update,
        errors: d.errors,
        rejected: d.rejected,
        summary: (
          <>
            {nf.format(d.new)} new · {nf.format(d.update)} updated ·{" "}
            {nf.format(d.same)} unchanged, from {nf.format(d.rows)} rows
            {d.saved && table.sync_note && (
              <> · {nf.format(d.synced)} passenger rows updated</>
            )}
            {d.date_order && (
              <span className="block text-xs opacity-80">
                Dates read as {ORDER_LABEL[d.date_order]}. Check the dates
                below; if they are wrong, change Date order and preview again.
              </span>
            )}
          </>
        ),
        details:
          !d.saved && d.changes.length > 0 ? (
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
                  render: (r) => <span className="text-xs">{r.line}</span>,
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
                {
                  key: "key",
                  title: "Key",
                  render: (r) => (
                    <span className="text-xs whitespace-nowrap">{r.key}</span>
                  ),
                },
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
          ) : undefined,
      })}
    />
  );
}
