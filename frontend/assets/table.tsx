"use client";

// Tabel data bersama (Flight Aggregates, Users, Master, detail penumpang).
//   - header sticky, kolom pertama sticky kiri, kolom aksi sticky kanan
//   - garis bawah header = inset shadow (border-b th sticky hilang saat scroll)
//   - sort per kolom (opsional, + sort baris kedua header)
//   - di bawah lg: kartu (judul = kolom pertama), atau tabel kalau cards=false
// Lapisan: sel biasa < kolom sticky (z-[1]) < header (z-10) < pojok (z-20)

import { LucideIcon, PencilLine } from "lucide-react";
import { ReactNode } from "react";
import { AssetLayoutScrolly } from "./layout";

const TH_BASE =
  "sticky top-0 h-10 bg-slate-100 px-3 text-[0.6875rem] font-semibold whitespace-nowrap text-slate-500";
export const TH = `${TH_BASE} z-10 shadow-[inset_0_-1px_0_var(--color-slate-300)]`;
export const TH_CORNER = `${TH_BASE} left-0 z-20 shadow-[inset_0_-1px_0_var(--color-slate-300),6px_0_8px_-6px_rgb(15_23_42/0.18)]`;
const TH_RIGHT = `${TH_BASE} right-0 z-20 shadow-[inset_0_-1px_0_var(--color-slate-300),-6px_0_8px_-6px_rgb(15_23_42/0.18)]`;
export const TD = "border-b border-slate-200 p-3 align-middle";
export const TD_FIRST =
  "sticky left-0 z-[1] bg-slate-100 p-3 font-semibold whitespace-nowrap text-slate-700 shadow-[inset_0_-1px_0_var(--color-slate-200),6px_0_8px_-6px_rgb(15_23_42/0.18)] duration-200 in-[tr:hover]:bg-slate-50";
const TD_RIGHT =
  "sticky right-0 z-[1] bg-slate-100 p-3 shadow-[inset_0_-1px_0_var(--color-slate-200),-6px_0_8px_-6px_rgb(15_23_42/0.18)] duration-200 in-[tr:hover]:bg-slate-50";

export type DataColumn<T> = {
  key: string;
  title: string;
  align?: "left" | "right";
  render: (row: T) => ReactNode;
  // Baris kedua header dengan sort sendiri (mis. kolom pendamping)
  sub?: { key: string; title: string };
  sortable?: boolean; // default: true kalau tabel punya sort
};

export type DataSort = {
  key: string;
  dir: "asc" | "desc";
  onSort: (key: string) => void;
};

export function AssetDataTable<T>({
  rows,
  columns,
  first,
  rowKey,
  onRowClick,
  selected,
  rowClass,
  action,
  sort,
  empty = "No data found.",
  height = "max-h-[70vh]",
  cards = true,
  card,
}: {
  rows: T[];
  columns: DataColumn<T>[];
  // Kolom pertama sticky (identitas baris)
  first?: { title: string; render: (row: T) => ReactNode };
  rowKey: (row: T, index: number) => string;
  onRowClick?: (row: T) => void;
  // Baris yang sedang dipilih (mis. detailnya sedang dibuka di bawah tabel)
  selected?: (row: T) => boolean;
  // Kelas tambahan per baris (mis. sub-baris / subtotal pivot)
  rowClass?: (row: T) => string;
  // Tombol aksi sticky kanan (mis. Edit, Duplicate); kosong = tanpa kolom aksi
  action?: RowAction<T> | RowAction<T>[];
  sort?: DataSort;
  empty?: ReactNode;
  height?: string;
  // Di bawah lg tampil sebagai kartu (default) atau tetap tabel
  cards?: boolean;
  // Isi kartu mobile: judul, info kecil, badge, dan kolom yang ditampilkan
  card?: {
    title?: (row: T) => ReactNode;
    meta?: (row: T) => ReactNode;
    badge?: (row: T) => ReactNode;
    columns?: string[];
  };
}) {
  const acts = action ? (Array.isArray(action) ? action : [action]) : [];
  if (rows.length === 0)
    return (
      <AssetLayoutScrolly className="h-40 p-3">
        <div className="flex h-full items-center justify-center text-center text-slate-500">
          {empty}
        </div>
      </AssetLayoutScrolly>
    );

  const arrow = (k: string) =>
    sort?.key === k ? (sort.dir === "asc" ? " ↑" : " ↓") : "";
  const ariaSort = (k: string) =>
    sort?.key === k
      ? sort.dir === "asc"
        ? ("ascending" as const)
        : ("descending" as const)
      : ("none" as const);
  const head = (key: string, title: string, sortable: boolean) =>
    sort && sortable ? (
      <button
        type="button"
        onClick={() => sort.onSort(key)}
        className="cursor-pointer hover:text-sky-800"
      >
        {title}
        {arrow(key)}
      </button>
    ) : (
      title
    );
  const align = (c: DataColumn<T>) =>
    c.align === "right" ? "text-right" : "text-left";
  const shownOnCard = card?.columns
    ? columns.filter((c) => card.columns!.includes(c.key))
    : columns;

  return (
    <>
      <AssetLayoutScrolly
        className={`h-fit p-1 ${cards ? "hidden lg:block" : ""}`}
      >
        <div className={`${height} overflow-auto rounded-xl`}>
          <table className="mx-auto md:w-max">
            <thead>
              <tr>
                {first && (
                  <th className={`${TH_CORNER} text-left`}>{first.title}</th>
                )}
                {columns.map((c) => {
                  const sortable = c.sortable ?? true;
                  return (
                    <th
                      key={c.key}
                      aria-sort={sort && sortable ? ariaSort(c.key) : undefined}
                      className={`${TH} ${align(c)}`}
                    >
                      {head(c.key, c.title, sortable)}
                      {c.sub && (
                        <button
                          type="button"
                          onClick={() => sort?.onSort(c.sub!.key)}
                          disabled={!sort}
                          className={`block w-full text-[0.625rem] font-normal text-slate-400 enabled:cursor-pointer enabled:hover:text-sky-800 ${align(c)}`}
                        >
                          {c.sub.title}
                          {arrow(c.sub.key)}
                        </button>
                      )}
                    </th>
                  );
                })}
                {acts.length > 0 && (
                  <th className={`${TH_RIGHT} text-center`}>Action</th>
                )}
              </tr>
            </thead>
            <tbody>
              {rows.map((r, i) => (
                <tr
                  key={rowKey(r, i)}
                  onClick={onRowClick ? () => onRowClick(r) : undefined}
                  tabIndex={onRowClick ? 0 : undefined}
                  onKeyDown={
                    onRowClick
                      ? (e) => e.key === "Enter" && onRowClick(r)
                      : undefined
                  }
                  aria-selected={selected ? selected(r) : undefined}
                  className={`duration-200 ${rowClass?.(r) ?? ""} ${
                    selected?.(r)
                      ? "bg-sky-100 shadow-[inset_3px_0_0_var(--color-sky-700)]"
                      : ""
                  } ${
                    onRowClick
                      ? "cursor-pointer outline-none hover:bg-white/60 focus-visible:bg-white/60"
                      : "hover:bg-white/60"
                  }`}
                >
                  {first && <td className={TD_FIRST}>{first.render(r)}</td>}
                  {columns.map((c) => (
                    <td key={c.key} className={`${TD} ${align(c)}`}>
                      {c.render(r)}
                    </td>
                  ))}
                  {acts.length > 0 && (
                    <td className={TD_RIGHT}>
                      <ActionButtons acts={acts} row={r} />
                    </td>
                  )}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </AssetLayoutScrolly>

      {cards && (
        <ul className="flex flex-col gap-3 lg:hidden">
          {rows.map((r, i) => (
            <li
              key={rowKey(r, i)}
              className={`rounded-xl bg-slate-100 p-3 ${rowClass?.(r) ?? ""} ${
                selected?.(r) ? "ring-2 ring-sky-700" : "ring ring-white"
              }`}
            >
              <div
                role={onRowClick ? "button" : undefined}
                tabIndex={onRowClick ? 0 : undefined}
                onClick={onRowClick ? () => onRowClick(r) : undefined}
                onKeyDown={
                  onRowClick
                    ? (e) => e.key === "Enter" && onRowClick(r)
                    : undefined
                }
                className={onRowClick ? "cursor-pointer" : ""}
              >
                <div className="flex items-center justify-between gap-2">
                  <span className="min-w-0 font-semibold break-words text-slate-800">
                    {(card?.title ?? first?.render)?.(r)}
                  </span>
                  {card?.badge?.(r)}
                </div>
                {card?.meta && (
                  <div className="text-xs text-slate-500">{card.meta(r)}</div>
                )}
                <dl className="mt-2 grid grid-cols-1 gap-x-3 gap-y-1 text-xs sm:grid-cols-2">
                  {shownOnCard.map((c) => (
                    <div
                      key={c.key}
                      className="flex items-start justify-between gap-2"
                    >
                      <dt className="shrink-0 text-slate-500">{c.title}</dt>
                      <dd className="min-w-0 text-right">{c.render(r)}</dd>
                    </div>
                  ))}
                </dl>
              </div>
              {acts.length > 0 && (
                <div className="mt-2 flex justify-end">
                  <ActionButtons acts={acts} row={r} />
                </div>
              )}
            </li>
          ))}
        </ul>
      )}
    </>
  );
}

export type RowAction<T> = {
  label: string;
  icon?: LucideIcon;
  onClick: (row: T) => void;
  light?: boolean; // aksi sekunder (tombol putih)
  danger?: boolean; // aksi yang menghapus (tombol merah muda)
};

function ActionButtons<T>({ acts, row }: { acts: RowAction<T>[]; row: T }) {
  return (
    <div className="flex items-center justify-center gap-1.5">
      {acts.map((a) => {
        const Icon = a.icon ?? PencilLine;
        return (
          <button
            key={a.label}
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              a.onClick(row);
            }}
            className={`inline-flex cursor-pointer items-center gap-1 rounded-lg px-2.5 py-1 text-xs font-semibold duration-200 ${
              a.danger
                ? "bg-white text-red-700 ring-1 ring-red-200 hover:bg-red-50"
                : a.light
                  ? "bg-white text-slate-700 ring-1 ring-slate-300 hover:bg-slate-50"
                  : "bg-sky-800 text-white hover:bg-sky-700"
            }`}
          >
            <Icon className="h-3.5 w-3.5" aria-hidden="true" />
            {a.label}
          </button>
        );
      })}
    </div>
  );
}
