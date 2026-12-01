"use client";

import {
  AssetLayoutScrolly,
  AssetLayoutTable,
  AssetLayoutTbodym,
  AssetLayoutThead,
} from "@/assets/layout";
import { formatByKind, isNumericKind } from "@/lib/kpi";
import { detailColumnType } from "../../models/model";

// Tabel generik: kolom & cara tampil datang dari format (user_format)
export default function TableDetail({
  columns,
  rows,
  emptyText,
}: {
  columns: detailColumnType[];
  rows: Record<string, unknown>[];
  emptyText: string;
}) {
  if (!rows || rows.length === 0 || columns.length === 0)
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
        <AssetLayoutThead object={head} />
        <tbody>
          {rows.map((row, idx) => (
            <tr key={idx} className="hover:bg-white/60">
              {columns.map((c) => (
                <AssetLayoutTbodym key={c.key}>
                  <div
                    className={`w-full max-w-60 wrap-break-word whitespace-normal ${
                      isNumericKind(c.kind) ? "text-right tabular-nums" : ""
                    }`}
                  >
                    {formatByKind(c.kind, row[c.key])}
                  </div>
                </AssetLayoutTbodym>
              ))}
            </tr>
          ))}
        </tbody>
      </AssetLayoutTable>
    </AssetLayoutScrolly>
  );
}
