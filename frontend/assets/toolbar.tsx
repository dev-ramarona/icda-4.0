"use client";

// Toolbar tabel bersama: kotak cari (langsung bereaksi, 400 ms setelah
// berhenti mengetik), kontrol tambahan, chip filter aktif (×), dan aksi
// (Create, Download) di kanan. Dipakai Users dan Master.

import { Plus, Search, X } from "lucide-react";
import { ReactNode, useRef, useState } from "react";
import { AssetLayoutScrolly } from "./layout";

const DEBOUNCE = 400;

export function AssetToolbar({
  search,
  children,
  chips,
  actions,
}: {
  search?: {
    value: string;
    placeholder: string;
    onSearch: (v: string) => void;
    upper?: boolean; // nilai dikirim huruf besar (kode)
  };
  children?: ReactNode;
  chips?: { key: string; label: ReactNode; onRemove: () => void }[];
  actions?: ReactNode;
}) {
  return (
    <AssetLayoutScrolly className="h-fit p-1">
      <div className="flex flex-col gap-2 p-1">
        <div className="flex flex-wrap items-center gap-2">
          {search && <SearchBox {...search} />}
          {children}
          {actions && (
            <div className="ml-auto flex items-center gap-2">{actions}</div>
          )}
        </div>
        {chips && chips.length > 0 && (
          <div className="flex flex-wrap gap-2">
            {chips.map((c) => (
              <span
                key={c.key}
                className="inline-flex items-center gap-1.5 rounded-lg bg-amber-50 py-1 pr-1 pl-2.5 text-xs font-semibold text-amber-900 ring-1 ring-amber-200"
              >
                {c.label}
                <button
                  type="button"
                  onClick={c.onRemove}
                  aria-label="Remove filter"
                  className="cursor-pointer rounded p-0.5 text-amber-700 hover:bg-amber-100"
                >
                  <X className="h-3.5 w-3.5" />
                </button>
              </span>
            ))}
          </div>
        )}
      </div>
    </AssetLayoutScrolly>
  );
}

function SearchBox({
  value,
  placeholder,
  onSearch,
  upper,
}: {
  value: string;
  placeholder: string;
  onSearch: (v: string) => void;
  upper?: boolean;
}) {
  const [text, setText] = useState(value);
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null);
  // Ikuti nilai URL (mis. setelah reset dari luar), tanpa effect
  const [synced, setSynced] = useState(value);
  if (value !== synced) {
    setSynced(value);
    setText(value);
  }
  const change = (v: string) => {
    const next = upper ? v.toUpperCase() : v;
    setText(next);
    if (timer.current) clearTimeout(timer.current);
    timer.current = setTimeout(() => onSearch(next.trim()), DEBOUNCE);
  };
  return (
    <label className="flex h-9 min-w-56 flex-1 items-center gap-2 rounded-lg bg-white px-3 ring ring-slate-200 md:h-8">
      <Search className="h-4 w-4 shrink-0 text-slate-400" aria-hidden="true" />
      <input
        value={text}
        onChange={(e) => change(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Enter") {
            if (timer.current) clearTimeout(timer.current);
            onSearch(text.trim());
          }
        }}
        placeholder={placeholder}
        aria-label={placeholder}
        className="w-full min-w-0 bg-transparent text-sm outline-none"
      />
      {text && (
        <button
          type="button"
          onClick={() => {
            if (timer.current) clearTimeout(timer.current);
            setText("");
            onSearch("");
          }}
          aria-label="Clear search"
          className="cursor-pointer rounded p-0.5 text-slate-400 hover:bg-slate-100"
        >
          <X className="h-3.5 w-3.5" />
        </button>
      )}
    </label>
  );
}

// Tombol utama toolbar (Create ...)
export function AssetCreateButton({
  label,
  onClick,
}: {
  label: string;
  onClick: () => void;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      className="inline-flex h-9 cursor-pointer items-center gap-1 rounded-lg bg-sky-800 px-3 text-xs font-semibold whitespace-nowrap text-white duration-200 hover:bg-sky-700 md:h-8"
    >
      <Plus className="h-4 w-4" aria-hidden="true" />
      {label}
    </button>
  );
}
