"use client";

// Halaman satu tabel master: pemilih tabel, toolbar (cari, rentang
// tanggal, Create, Download), tabel bersama, pagination, form (modal).
// Kolom & cara tampil datang dari definisi tabel di backend.

import { AssetDownload } from "@/assets/download";
import { openDatePicker } from "@/assets/date";
import AssetLayoutGrid from "@/assets/layout";
import { AssetBusy } from "@/assets/loading";
import AssetPagination from "@/assets/pagination";
import { AssetDataTable } from "@/assets/table";
import { AssetCreateButton, AssetToolbar } from "@/assets/toolbar";
import { fmtYymmdd, formatByKind, isNumericKind } from "@/lib/kpi";
import { HandleQueryReplace } from "@/lib/query";
import { ChevronLeft } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import {
  masterFormType,
  masterMissingType,
  masterRowType,
  masterTableType,
  queryMasterType,
} from "../models/model";
import FormMaster from "./form";
import { AssetGroupPicker } from "@/assets/picker";
import { AssetField, FIELD_TEXT } from "@/assets/field";

// Kelompok tabel master di pemilih tabel
const TABLE_GROUPS = [
  {
    label: "Flight & time",
    subs: ["FLIGHTLIST", "FLIGHTNUMBER", "FLIGHTHOUR", "BLOCKTIME", "MILEAGE"],
  },
  {
    label: "Fare, tax & cost",
    subs: [
      "FAREBASE",
      "TAXES",
      "CURRENCY",
      "CLASSLEVEL",
      "FREEBAGGAGE",
      "COSTPERHOUR",
    ],
  },
  { label: "Region & seats", subs: ["REGION", "SEATASSIGN"] },
  { label: "Charter & join flight", subs: ["CHARTER", "JOINFLIGHT"] },
];
import { UploadButtons, UploadPanel } from "./upload";
import { ActionMasterDelete } from "../handlers/action";
import { RowAction } from "@/assets/table";
import { Trash2 } from "lucide-react";
import { tableHref } from "./tables";

export default function MasterView({
  tables,
  table,
  rows,
  total,
  error,
  querys,
  openUpload = false,
  openForm,
  blankTotal,
  missing,
  backToErrors,
}: {
  tables: masterTableType[];
  table: masterTableType;
  rows: masterRowType[];
  total: number;
  error?: string;
  querys: queryMasterType;
  openUpload?: boolean;
  openForm?: masterFormType; // form langsung terbuka (link dari Pending errors)
  blankTotal?: number; // jumlah baris yang perlu dilengkapi (table.blank)
  missing?: { items: masterMissingType[]; total: number } | null;
  backToErrors?: string; // dibuka dari Pending errors: link kembali
}) {
  const [form, formSet] = useState<masterFormType | undefined>(openForm);
  // "open" dipakai sekali: dibuang dari URL supaya refresh tidak membuka form lagi
  useEffect(() => {
    if (!openForm) return;
    const url = new URL(window.location.href);
    url.searchParams.delete("open");
    window.history.replaceState(null, "", url.pathname + url.search);
  }, [openForm]);
  const [upload, uploadSet] = useState(openUpload);
  // Hasil hapus terakhir (pesan di atas tabel)
  const [removed, removedSet] = useState<{ ok: boolean; text: string }>();
  const [removing, removingSet] = useState(false);
  const keyText = (row: masterRowType) =>
    table.fields
      .filter((f) => f.is_key && !f.virtual)
      .map((f) => formatByKind(f.kind, row[f.key]))
      .join(" · ");
  const remove = async (row: masterRowType) => {
    if (
      !window.confirm(
        `Remove ${table.title} ${keyText(row)}?${
          table.sync_note
            ? "\n\nThe passenger data of this flight is put back as it was before it was added here."
            : ""
        }`,
      )
    )
      return;
    removingSet(true);
    const out = await ActionMasterDelete(table.sub, String(row.id ?? ""));
    removingSet(false);
    removedSet({ ok: !out.error, text: out.error ?? out.message ?? "" });
    if (!out.error) router.refresh();
  };
  const rowActions: RowAction<masterRowType>[] = [];
  if (table.can_update)
    rowActions.push({
      label: "Edit",
      onClick: (row) => formSet({ row, create: false, nonce: Date.now() }),
    });
  if (table.can_delete)
    rowActions.push({
      label: "Remove",
      icon: Trash2,
      danger: true,
      onClick: (row) => {
        if (!removing) remove(row);
      },
    });
  const [replace, waiting] = HandleQueryReplace();
  const router = useRouter();
  const columns = table.fields.filter((f) => !f.virtual);
  const labelOf = (key: string) =>
    table.fields.find((f) => f.key === key)?.label ?? key;
  const [first, ...rest] = columns;
  const searchable = (table.search ?? [])
    .map((key) => table.fields.find((f) => f.key === key)?.label ?? key)
    .map((label) => label.toLowerCase())
    .join(", ");
  const cell = (key: string, kind: string, row: masterRowType) => (
    <div
      className={`max-w-60 wrap-break-word whitespace-normal ${
        isNumericKind(kind) ? "tabular-nums" : ""
      } ${key === "hstory" ? "text-[0.625rem] text-slate-500" : ""}`}
    >
      {formatByKind(kind, row[key])}
    </div>
  );
  const dateInput = (key: "date_start" | "date_end", label: string) => (
    <AssetField kind="date" prefix={label} className="w-48">
      <input
        type="date"
        value={querys[key] ?? ""}
        onClick={(e) => openDatePicker(e.currentTarget)}
        onChange={(e) => replace({ [key]: e.target.value, page: "" })}
        className={`${FIELD_TEXT} cursor-pointer`}
      />
    </AssetField>
  );

  return (
    <AssetLayoutGrid label={table.title}>
      <AssetBusy busy={waiting || removing} className="flex flex-col gap-3">
        {/* Pemilih tabel */}
        <div className="flex flex-wrap items-center justify-center gap-2">
          <Link
            href="/private/master"
            className="inline-flex h-9 items-center gap-1 rounded-lg bg-white px-3 text-xs font-semibold text-slate-600 ring-1 ring-slate-200 duration-200 hover:bg-slate-50"
          >
            <ChevronLeft className="h-4 w-4" />
            All tables
          </Link>
          <AssetGroupPicker
            label="Table"
            value={table.sub}
            onChange={(sub) => router.push(tableHref(sub))}
            groups={TABLE_GROUPS.map((g) => ({
              label: g.label,
              items: tables
                .filter((t) => g.subs.includes(t.sub))
                .map((t) => ({
                  key: t.sub,
                  label: t.title,
                  desc: t.description,
                })),
            })).concat({
              label: "Other",
              items: tables
                .filter(
                  (t) => !TABLE_GROUPS.some((g) => g.subs.includes(t.sub)),
                )
                .map((t) => ({
                  key: t.sub,
                  label: t.title,
                  desc: t.description,
                })),
            })}
          />
        </div>
        <p className="text-center text-sm text-slate-500">
          {table.description}
          {table.read_only && " Read only."}
        </p>

        <FormMaster table={table} actionData={form} actionSet={formSet} />

        {backToErrors && (
          <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-sky-50 px-3 py-2 text-sm text-sky-900 ring-1 ring-sky-200">
            <span>
              Opened from Pending errors. After saving, go back and click{" "}
              <b>Recheck</b> so the flights use the new master data.
            </span>
            <Link
              href={backToErrors}
              className="inline-flex h-8 items-center gap-1 rounded-lg bg-sky-800 px-3 text-xs font-semibold text-white duration-200 hover:bg-sky-700"
            >
              <ChevronLeft className="h-4 w-4" />
              Back to pending errors
            </Link>
          </div>
        )}

        {table.blank && !!blankTotal && !querys.blank && (
          <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-amber-50 px-3 py-2 text-sm text-amber-900 ring-1 ring-amber-200">
            <span>
              <b>{blankTotal}</b> rows have no{" "}
              {labelOf(table.blank).toLowerCase()} yet. They are listed first
              and marked yellow.
            </span>
            <button
              type="button"
              onClick={() => replace({ blank: "1", page: "" })}
              className="inline-flex h-8 cursor-pointer items-center rounded-lg bg-white px-3 text-xs font-semibold text-amber-900 ring-1 ring-amber-300 duration-200 hover:bg-amber-100"
            >
              Show only these
            </button>
          </div>
        )}

        {missing && missing.total > 0 && (
          <MissingBox
            table={table}
            missing={missing}
            labelOf={labelOf}
            onOpen={(values) =>
              replace({
                ...Object.fromEntries(
                  (table.missing?.keys ?? []).map((k) => [
                    `eq_${k}`,
                    values[k] ?? "",
                  ]),
                ),
                open: "1",
                page: "",
                search: "",
              })
            }
          />
        )}

        <AssetToolbar
          search={{
            value: querys.search ?? "",
            placeholder: `Search ${searchable}`,
            upper: true,
            onSearch: (v) => replace({ search: v, page: "" }),
          }}
          chips={[
            ...(querys.date_start || querys.date_end
              ? [
                  {
                    key: "date",
                    label: `Date ${querys.date_start || "…"} – ${querys.date_end || "…"}`,
                    onRemove: () =>
                      replace({ date_start: "", date_end: "", page: "" }),
                  },
                ]
              : []),
            ...Object.entries(querys.eq ?? {}).map(([key, value]) => ({
              key: `eq_${key}`,
              label: `${labelOf(key)} ${value}`,
              onRemove: () => replace({ [`eq_${key}`]: "", page: "" }),
            })),
            ...(querys.blank
              ? [
                  {
                    key: "blank",
                    label: `Only rows without ${labelOf(table.blank ?? "").toLowerCase()}`,
                    onRemove: () => replace({ blank: "", page: "" }),
                  },
                ]
              : []),
          ]}
          actions={
            <>
              {table.can_create && (
                <AssetCreateButton
                  label="Create"
                  onClick={() =>
                    formSet({ row: {}, create: true, nonce: Date.now() })
                  }
                />
              )}
              {table.can_upload && (
                <UploadButtons
                  sub={table.sub}
                  open={upload}
                  onToggle={() => uploadSet((v) => !v)}
                />
              )}
              {table.can_download && (
                <AssetDownload
                  target={`master-${table.sub}`}
                  params={{
                    search: querys.search,
                    date_start: table.date_field ? querys.date_start : null,
                    date_end: table.date_field ? querys.date_end : null,
                  }}
                />
              )}
            </>
          }
        >
          {table.date_field && (
            <>
              {dateInput("date_start", "From")}
              {dateInput("date_end", "To")}
            </>
          )}
        </AssetToolbar>

        {table.can_upload && upload && (
          <UploadPanel
            key={table.sub}
            table={table}
            onClose={() => uploadSet(false)}
          />
        )}

        {removed && (
          <div
            role="status"
            className={`flex items-center justify-between gap-2 rounded-lg px-3 py-2 text-sm ring-1 ${
              removed.ok
                ? "bg-green-50 text-green-900 ring-green-200"
                : "bg-red-50 text-red-800 ring-red-200"
            }`}
          >
            {removed.text}
            <button
              type="button"
              onClick={() => removedSet(undefined)}
              className="cursor-pointer text-xs font-semibold underline"
            >
              Close
            </button>
          </div>
        )}

        <AssetDataTable
          rows={first ? rows : []}
          rowKey={(r, i) => String(r.id ?? i)}
          empty={error || "No data found. Try changing the search."}
          height="max-h-120"
          first={
            first
              ? {
                  title: first.label,
                  render: (r) => cell(first.key, first.kind, r),
                }
              : undefined
          }
          columns={rest.map((c) => ({
            key: c.key,
            title: c.label,
            align: isNumericKind(c.kind) ? "right" : "left",
            render: (r: masterRowType) => cell(c.key, c.kind, r),
          }))}
          rowClass={(r) =>
            table.blank && isBlank(r[table.blank]) ? "bg-amber-50" : ""
          }
          action={rowActions.length > 0 ? rowActions : undefined}
        />

        <AssetPagination
          currentPage={Number(querys.page) || 1}
          limit={Number(querys.limit) || 20}
          total={total}
          queryKey="page"
        />
      </AssetBusy>
    </AssetLayoutGrid>
  );
}

const isBlank = (v: unknown) =>
  v === undefined || v === null || v === "" || v === 0;

// Data yang dicari proses tapi belum ada / masih kosong di tabel ini (dari
// Pending errors). Tombol membuka form Create (terisi key-nya) atau Edit.
function MissingBox({
  table,
  missing,
  labelOf,
  onOpen,
}: {
  table: masterTableType;
  missing: { items: masterMissingType[]; total: number };
  labelOf: (key: string) => string;
  onOpen: (values: Record<string, string>) => void;
}) {
  const keys = table.missing?.keys ?? [];
  return (
    <div className="flex flex-col gap-2 rounded-lg bg-amber-50 p-3 text-sm text-amber-900 ring-1 ring-amber-200">
      <div>
        <b>Missing from master: {missing.total}</b>. Flights in Pending errors
        need these rows. Add them, then Recheck in Pending errors.
      </div>
      <div className="flex max-h-60 flex-wrap gap-2 overflow-y-auto">
        {missing.items.map((m) => {
          const can = m.exists ? table.can_update : table.can_create;
          const text = keys
            .map((k) => `${labelOf(k)} ${m.values[k] || "(empty)"}`)
            .join(" · ");
          const dates =
            m.first === m.last
              ? fmtYymmdd(m.first)
              : `${fmtYymmdd(m.first)} – ${fmtYymmdd(m.last)}`;
          return (
            <div
              key={keys.map((k) => m.values[k]).join("|")}
              className="flex items-center gap-2 rounded-lg bg-white py-1 pr-1 pl-2.5 text-xs ring-1 ring-amber-200"
            >
              <span>
                <b>{text}</b>
                <span className="text-amber-800/80">
                  {" "}
                  · {m.count} errors · {dates}
                </span>
              </span>
              {can && (
                <button
                  type="button"
                  onClick={() => onOpen(m.values)}
                  className="inline-flex h-7 cursor-pointer items-center rounded-md bg-amber-600 px-2.5 font-semibold text-white duration-200 hover:bg-amber-700"
                >
                  {m.exists ? "Edit" : "Create"}
                </button>
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
}
