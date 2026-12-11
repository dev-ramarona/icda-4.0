"use client";

// Kerangka satu tab Users (accounts / roles / formats / permits): toolbar
// (cari, chip "perlu perhatian", Create, Download), tabel bersama, dan
// pagination. Form (modal) diberikan oleh view masing-masing tab.

import { AssetCell } from "@/assets/cell";
import { AssetDownload } from "@/assets/download";
import AssetLayoutGrid from "@/assets/layout";
import AssetPagination from "@/assets/pagination";
import { AssetDataTable, RowAction } from "@/assets/table";
import { Copy } from "lucide-react";
import { AssetCreateButton, AssetToolbar } from "@/assets/toolbar";
import { HandleQueryReplace } from "@/lib/query";
import { AssetBusy } from "@/assets/loading";
import { ReactNode, useState } from "react";
import { filtersType, queryUserType } from "../../models/model";
import { USER_TABS, UserTab } from "./tabs";

// Kolom yang tidak pernah ditampilkan
const HIDDEN = ["createn", "password"];

export default function ManageShell<T extends object>({
  tab,
  rows,
  total,
  error,
  querys,
  firstKey,
  blank,
  canCreate,
  canUpdate,
  canDownload,
  toEdit,
  toCopy,
  renderForm,
}: {
  tab: UserTab;
  rows: T[];
  total: number;
  error?: string;
  querys: queryUserType;
  firstKey: keyof T & string; // kolom pertama (identitas baris)
  blank: T; // data kosong untuk Create
  canCreate: boolean;
  canUpdate: boolean;
  canDownload: boolean;
  toEdit?: (row: T) => T; // mis. kosongkan password sebelum edit
  toCopy?: (row: T) => T; // isi form Create dari baris ini (Duplicate)
  renderForm: (
    data: T | undefined,
    set: React.Dispatch<React.SetStateAction<T | undefined>>,
  ) => ReactNode;
}) {
  const [form, formSet] = useState<T>();
  const [replace, waiting] = HandleQueryReplace();
  const meta = USER_TABS.find((t) => t.tab === tab)!;
  const keys = rows[0]
    ? Object.keys(rows[0]).filter((k) => !HIDDEN.includes(k) && k !== firstKey)
    : [];
  const value = (row: T, k: string) => (row as Record<string, unknown>)[k];
  const actions: RowAction<T>[] = [];
  if (canUpdate)
    actions.push({
      label: "Edit",
      onClick: (r) => formSet(toEdit ? toEdit(r) : r),
    });
  if (canCreate && toCopy)
    actions.push({
      label: "Duplicate",
      icon: Copy,
      light: true,
      onClick: (r) => formSet(toCopy(r)),
    });

  return (
    <AssetLayoutGrid label={meta.title}>
      <AssetBusy busy={waiting} className="flex flex-col gap-3">
        {renderForm(form, formSet)}

        <AssetToolbar
          search={{
            value: querys.search ?? "",
            placeholder: meta.placeholder,
            onSearch: (v) => replace({ search: v, page: "" }),
          }}
          chips={
            querys.issue
              ? [
                  {
                    key: "issue",
                    label: `Showing only ${meta.title.toLowerCase()}: ${meta.issue}`,
                    onRemove: () => replace({ issue: "", page: "" }),
                  },
                ]
              : []
          }
          actions={
            <>
              {canCreate && (
                <AssetCreateButton
                  label={`Create ${meta.single}`}
                  onClick={() => formSet({ ...blank })}
                />
              )}
              {canDownload && (
                <AssetDownload
                  target={`user-${meta.sub.toLowerCase()}`}
                  params={{ search: querys.search }}
                />
              )}
            </>
          }
        />

        <AssetDataTable
          rows={rows}
          rowKey={(r, i) => String(value(r, firstKey) ?? i)}
          empty={error || `No ${meta.title.toLowerCase()} found.`}
          height="max-h-120"
          first={{
            title: firstKey,
            render: (r) => String(value(r, firstKey) ?? ""),
          }}
          columns={keys.map((k) => ({
            key: k,
            title: k,
            render: (r: T) =>
              k === "filters" && Array.isArray(value(r, k)) ? (
                <FilterChips filters={value(r, k) as filtersType[]} />
              ) : (
                <AssetCell name={k} value={value(r, k)} />
              ),
          }))}
          action={actions}
        />

        <AssetPagination
          currentPage={querys.page || 1}
          limit={querys.limit || 10}
          total={total}
          queryKey="page"
        />
      </AssetBusy>
    </AssetLayoutGrid>
  );
}

// Filter data role sebagai aturan yang mudah dibaca: "region in JKT, SUB"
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
