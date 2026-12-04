"use client";

import { AssetDataTable } from "@/assets/table";
import { formatByKind, isNumericKind } from "@/lib/kpi";
import { detailColumnType } from "../../models/model";

// Tabel detail penumpang: kolom & cara tampil datang dari format (user_format).
// Memakai tabel bersama (AssetDataTable) seperti halaman lain.
export default function TableDetail({
  columns,
  rows,
  emptyText,
}: {
  columns: detailColumnType[];
  rows: Record<string, unknown>[];
  emptyText: string;
}) {
  return (
    <AssetDataTable
      rows={columns.length === 0 ? [] : rows}
      rowKey={(_, i) => String(i)}
      empty={emptyText}
      height="max-h-120"
      columns={columns.map((c) => ({
        key: c.key,
        title: c.label,
        align: isNumericKind(c.kind) ? "right" : "left",
        render: (row: Record<string, unknown>) => (
          <div
            className={`max-w-60 wrap-break-word whitespace-normal ${
              isNumericKind(c.kind) ? "tabular-nums" : ""
            }`}
          >
            {formatByKind(c.kind, row[c.key])}
          </div>
        ),
      }))}
    />
  );
}
