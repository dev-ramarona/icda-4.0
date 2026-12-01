"use client";

import {
  AssetLayoutScrolly,
  AssetLayoutTable,
  AssetLayoutTbodym,
  AssetLayoutTbodyr,
  AssetLayoutThead,
} from "@/assets/layout";
import { formatByKind, isNumericKind } from "@/lib/kpi";
import { PencilLine } from "lucide-react";
import { masterFieldType, masterRowType } from "../models/model";

// Tabel generik: kolom & cara tampil datang dari definisi tabel di backend
export default function TableMaster({
  fields,
  rows,
  emptyText,
  onEdit,
}: {
  fields: masterFieldType[];
  rows: masterRowType[];
  emptyText: string;
  onEdit?: (row: masterRowType) => void; // kosong = tidak punya izin update
}) {
  const columns = fields.filter((f) => !f.virtual);
  if (!rows || rows.length === 0)
    return (
      <AssetLayoutScrolly className="h-40 p-3">
        <div className="flex h-full items-center justify-center text-center text-slate-500">
          {emptyText}
        </div>
      </AssetLayoutScrolly>
    );

  const head = Object.fromEntries(columns.map((c) => [c.label, ""]));
  return (
    <AssetLayoutScrolly className="h-120 p-3">
      <AssetLayoutTable>
        <AssetLayoutThead object={head} stickyr={onEdit ? ["Action"] : []} />
        <tbody>
          {rows.map((row, idx) => (
            <tr key={row.id ?? idx} className="hover:bg-white/60">
              {columns.map((c) => (
                <AssetLayoutTbodym key={c.key}>
                  <div
                    className={`w-full max-w-60 wrap-break-word whitespace-normal ${
                      isNumericKind(c.kind) ? "text-right tabular-nums" : ""
                    } ${c.key === "hstory" ? "text-[0.625rem] text-slate-500" : ""}`}
                  >
                    {formatByKind(c.kind, row[c.key])}
                  </div>
                </AssetLayoutTbodym>
              ))}
              {onEdit && (
                <AssetLayoutTbodyr>
                  <button
                    type="button"
                    onClick={() => onEdit(row)}
                    className="inline-flex cursor-pointer items-center gap-1 rounded-lg bg-sky-800 px-2.5 py-1 text-xs font-semibold text-white duration-200 hover:bg-sky-700"
                  >
                    <PencilLine className="h-3.5 w-3.5" aria-hidden="true" />
                    Edit
                  </button>
                </AssetLayoutTbodyr>
              )}
            </tr>
          ))}
        </tbody>
      </AssetLayoutTable>
    </AssetLayoutScrolly>
  );
}
