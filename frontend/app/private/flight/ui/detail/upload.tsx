"use client";

// Upload perbaikan format Revenue Error / Manifest Error, memakai panel
// upload bersama (AssetUploadPanel). Hanya kolom yang boleh diperbaiki yang
// ditulis; kolom lain di file diabaikan.

import { AssetDataTable } from "@/assets/table";
import {
  AssetUploadPanel,
  UPLOAD_BTN_DARK,
  UPLOAD_BTN_LIGHT,
} from "@/assets/upload";
import { Wrench } from "lucide-react";
import { useRouter } from "next/navigation";
import { ActionDetailFixUpload } from "../../handlers/detail-action";
import { detailFixUploadType, detailFormatType } from "../../models/model";

const nf = new Intl.NumberFormat("en-US");

// Kolom yang boleh diperbaiki per divisi (sama dengan backend handler_flight_fix.go)
const EDITABLE: Record<string, string> = {
  REVENUE:
    "NTA VCR, YQ VCR, YR VCR, Q fare (final IDR after proration), currency and rate (info), Non revenue?",
  MANIFEST:
    "Ticket number, Coupon number, Status, Airline / Flight number / Route VCR, Time issued, Remark user",
};

// Tombol di samping Download (alur download -> perbaiki -> upload di satu tempat)
export function FixUploadButton({
  open,
  onToggle,
}: {
  open: boolean;
  onToggle: () => void;
}) {
  return (
    <button
      type="button"
      className={open ? UPLOAD_BTN_DARK : UPLOAD_BTN_LIGHT}
      onClick={onToggle}
      aria-expanded={open}
      title="Upload the fixed Excel / CSV of this error list"
    >
      <Wrench className="h-4 w-4" /> Upload fixes
    </button>
  );
}

export function FixUploadPanel({
  format,
  onClose,
}: {
  format: detailFormatType;
  onClose: () => void;
}) {
  const router = useRouter();
  const revenue = format.sub === "REVENUE";

  return (
    <AssetUploadPanel<detailFixUploadType>
      id={`fix-${format.sub}`}
      title={`Upload fixes · ${format.title}`}
      steps={[
        <>
          <b>Download</b> this list with the button above (choose the dates
          first).
        </>,
        <>
          <b>Fix in Excel:</b> {EDITABLE[format.sub] ?? "-"}. Keep the{" "}
          <b>Primary key</b> column; other columns are ignored.
        </>,
        <>
          <b>Upload, check the preview, save.</b> Each row becomes CLEAR with
          your name.
        </>,
      ]}
      info={
        revenue
          ? "Fixed values stay when the date is processed again, and the flight totals are recalculated. The value before the fix is kept, so a fix can be undone."
          : "Fixed values stay when the date is processed again. Changing the ticket, coupon or route sends that passenger back to Revenue Error so the revenue is checked again."
      }
      run={(file, save, confirm) => {
        const form = new FormData();
        form.set("file", file);
        return ActionDetailFixUpload(format.key, form, save, confirm);
      }}
      onSaved={() => router.refresh()}
      onClose={onClose}
      describe={(d) => ({
        saved: d.saved,
        changes: d.changed + d.cleared,
        saveLabel: `Save ${nf.format(d.changed + d.cleared)} passengers`,
        errors: d.errors,
        rejected: d.rejected,
        warnings: d.warnings,
        summary: (
          <>
            {nf.format(d.changed)} fixed · {nf.format(d.cleared)} set CLEAR
            without changes · {nf.format(d.same)} already clear, from{" "}
            {nf.format(d.rows)} rows
            {d.recheck > 0 && (
              <> · {nf.format(d.recheck)} sent back to Revenue Error</>
            )}
            <span className="block text-xs opacity-80">
              Read:{" "}
              {d.columns.length ? d.columns.join(", ") : "no fixable column"}
              {d.ignored.length > 0 && <> · Ignored: {d.ignored.join(", ")}</>}
            </span>
          </>
        ),
        details:
          !d.saved && d.changes.length > 0 ? (
            <AssetDataTable
              rows={d.changes}
              rowKey={(r, i) => `${r.line}-${r.field}-${i}`}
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
                  title: "Primary key",
                  render: (r) => (
                    <span className="text-xs whitespace-nowrap">{r.key}</span>
                  ),
                },
                {
                  key: "field",
                  title: "Column",
                  render: (r) => (
                    <span className="text-xs whitespace-nowrap">{r.field}</span>
                  ),
                },
                {
                  key: "old",
                  title: "Before",
                  render: (r) => (
                    <span className="text-xs text-slate-500 line-through">
                      {r.old || "–"}
                    </span>
                  ),
                },
                {
                  key: "new",
                  title: "After",
                  render: (r) => (
                    <span className="text-xs font-semibold text-slate-800">
                      {r.new || "–"}
                      {r.recheck && (
                        <span className="ml-1 rounded bg-amber-100 px-1 text-[0.625rem] text-amber-900">
                          revenue recheck
                        </span>
                      )}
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
