import {
  AssetLayoutScrolly,
  AssetLayoutTable,
  AssetLayoutTbodym,
  AssetLayoutTbodyr,
  AssetLayoutThead,
} from "@/assets/layout";
import { AssetCell } from "@/assets/cell";
import { PencilLine } from "lucide-react";
import { filtersType } from "../../models/model";

// Columns never shown in the table
const HIDDEN = ["createn", "password"];

// Shared table for accounts, roles, formats and permits
export default function TableConfig<T extends object>({
  rows,
  onEdit,
  emptyText,
}: {
  rows: T[];
  onEdit?: (row: T) => void; // kosong = tidak punya izin update
  emptyText: string;
}) {
  if (!rows || rows.length === 0)
    return (
      <AssetLayoutScrolly className="h-40 p-3">
        <div className="flex h-full items-center justify-center text-slate-500">
          {emptyText}
        </div>
      </AssetLayoutScrolly>
    );

  const keys = Object.keys(rows[0]).filter((k) => !HIDDEN.includes(k));
  const head = Object.fromEntries(keys.map((k) => [k, ""]));

  return (
    <AssetLayoutScrolly className="h-120 p-3">
      <AssetLayoutTable>
        <AssetLayoutThead object={head} stickyr={onEdit ? ["Action"] : []} />
        <tbody>
          {rows.map((row, idx) => (
            <tr key={idx} className="hover:bg-white/60">
              {keys.map((key) => {
                const value = (row as Record<string, unknown>)[key];
                return (
                  <AssetLayoutTbodym key={key}>
                    {key === "filters" && Array.isArray(value) ? (
                      <FilterChips filters={value as filtersType[]} />
                    ) : (
                      <AssetCell name={key} value={value} />
                    )}
                  </AssetLayoutTbodym>
                );
              })}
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

// Role data filters as readable rules: "region in JKT, SUB"
function FilterChips({ filters }: { filters: filtersType[] }) {
  if (filters.length === 0)
    return <span className="text-slate-400">All data</span>;
  return (
    <div className="flex max-w-60 flex-col gap-1">
      {filters.map((f, idx) => (
        <span
          key={idx}
          className="rounded-md bg-white px-1.5 py-0.5 text-[0.625rem] ring-1 ring-slate-200"
        >
          <span className="font-semibold">{f.field}</span>{" "}
          {f.operator === "out" ? "not in" : "in"}{" "}
          <span className="font-semibold">{f.value?.join(", ")}</span>
        </span>
      ))}
    </div>
  );
}
