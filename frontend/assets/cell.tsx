"use client";

import { columnKind, formatCell, recordStatus } from "@/lib/kpi";
import { useState } from "react";
import { AssetStatus } from "./status";

// One table cell, formatted by its column (money, %, date, status, list)
export function AssetCell({ name, value }: { name: string; value: unknown }) {
  // Record status -> badge
  if (name === "status" && typeof value === "string") {
    const status = recordStatus(value);
    return status === "none" ? (
      <span>{value}</span>
    ) : (
      <AssetStatus status={status} label={value} size="xs" />
    );
  }

  // List of strings -> chips (panjang: diringkas, bisa dibuka)
  if (Array.isArray(value) && value.every((v) => typeof v !== "object"))
    return <ChipList items={value.map(String)} />;

  const kind = columnKind(name);
  const numeric = !["text", "status"].includes(kind);
  return (
    <div
      className={`w-full max-w-60 wrap-break-word whitespace-normal ${
        numeric ? "text-right tabular-nums" : ""
      }`}
    >
      {formatCell(name, value)}
    </div>
  );
}

// Daftar panjang (mis. 61 permit) membuat baris tabel sangat tinggi dan
// tombol aksi jauh di bawah. Tampilkan beberapa dulu + tombol "+N more".
const CHIP_PREVIEW = 4;

function ChipList({ items }: { items: string[] }) {
  const [open, openSet] = useState(false);
  if (items.length === 0) return <span className="text-slate-400">-</span>;
  const shown = open ? items : items.slice(0, CHIP_PREVIEW);
  const rest = items.length - CHIP_PREVIEW;
  return (
    <div className="flex max-w-60 flex-wrap justify-center gap-1">
      {shown.map((v, idx) => (
        <span
          key={idx}
          className="rounded-md bg-white px-1.5 py-0.5 text-[0.625rem] font-semibold whitespace-nowrap ring-1 ring-slate-200"
        >
          {v}
        </span>
      ))}
      {rest > 0 && (
        <button
          type="button"
          aria-expanded={open}
          onClick={(e) => {
            e.stopPropagation();
            openSet((o) => !o);
          }}
          className="cursor-pointer rounded-md bg-sky-50 px-1.5 py-0.5 text-[0.625rem] font-semibold whitespace-nowrap text-sky-800 ring-1 ring-sky-200 hover:bg-sky-100"
        >
          {open ? "Show less" : `+${rest} more`}
        </button>
      )}
    </div>
  );
}
