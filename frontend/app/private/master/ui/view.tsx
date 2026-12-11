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
import { formatByKind, isNumericKind } from "@/lib/kpi";
import { HandleQueryReplace } from "@/lib/query";
import { ChevronLeft } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import {
  masterFormType,
  masterRowType,
  masterTableType,
  queryMasterType,
} from "../models/model";
import FormMaster from "./form";
import { tableHref } from "./tables";

export default function MasterView({
  tables,
  table,
  rows,
  total,
  error,
  querys,
}: {
  tables: masterTableType[];
  table: masterTableType;
  rows: masterRowType[];
  total: number;
  error?: string;
  querys: queryMasterType;
}) {
  const [form, formSet] = useState<masterFormType>();
  const [replace, waiting] = HandleQueryReplace();
  const router = useRouter();
  const columns = table.fields.filter((f) => !f.virtual);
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
    <label className="flex h-9 cursor-pointer items-center gap-2 rounded-lg bg-white px-3 text-xs font-semibold text-slate-500 ring ring-slate-200 duration-200 focus-within:ring-2 focus-within:ring-sky-500 hover:bg-slate-50 md:h-8">
      {label}
      <input
        type="date"
        value={querys[key] ?? ""}
        onClick={(e) => openDatePicker(e.currentTarget)}
        onChange={(e) => replace({ [key]: e.target.value, page: "" })}
        className="bg-transparent text-sm font-medium text-slate-700 outline-none"
      />
    </label>
  );

  return (
    <AssetLayoutGrid label={table.title}>
      <AssetBusy busy={waiting} className="flex flex-col gap-3">
        {/* Pemilih tabel */}
        <div className="flex flex-wrap items-center justify-center gap-2">
          <Link
            href="/private/master"
            className="inline-flex h-9 items-center gap-1 rounded-lg bg-white px-3 text-xs font-semibold text-slate-600 ring-1 ring-slate-200 duration-200 hover:bg-slate-50 md:h-8"
          >
            <ChevronLeft className="h-4 w-4" />
            All tables
          </Link>
          <label className="flex h-9 items-center gap-2 rounded-lg bg-white px-3 text-xs font-semibold text-slate-500 ring-1 ring-slate-200 md:h-8">
            Table
            <select
              value={table.sub}
              onChange={(e) => router.push(tableHref(e.target.value))}
              className="cursor-pointer bg-transparent text-sm font-medium text-slate-700 outline-none"
            >
              {tables.map((t) => (
                <option key={t.sub} value={t.sub}>
                  {t.title}
                </option>
              ))}
            </select>
          </label>
        </div>
        <p className="text-center text-sm text-slate-500">
          {table.description}
          {table.read_only && " Read only."}
        </p>

        <FormMaster table={table} actionData={form} actionSet={formSet} />

        <AssetToolbar
          search={{
            value: querys.search ?? "",
            placeholder: `Search ${searchable}`,
            upper: true,
            onSearch: (v) => replace({ search: v, page: "" }),
          }}
          chips={
            querys.date_start || querys.date_end
              ? [
                  {
                    key: "date",
                    label: `Date ${querys.date_start || "…"} – ${querys.date_end || "…"}`,
                    onRemove: () =>
                      replace({ date_start: "", date_end: "", page: "" }),
                  },
                ]
              : []
          }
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
          action={
            table.can_update
              ? {
                  label: "Edit",
                  onClick: (row) =>
                    formSet({ row, create: false, nonce: Date.now() }),
                }
              : undefined
          }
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
