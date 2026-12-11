"use client";

// Pemilih permit & format untuk form Role. Key dipecah per bagian supaya
// bisa dicentang per kotak, per baris, per kolom, atau per grup sekaligus:
//   PMT:<MENU>:<SUB>:<MODULE>:<AKSI>  -> grup MENU, baris SUB·MODULE, kolom AKSI
//   FMT:<MENU>:<SUB>:<MODULE>:<NAMA>  -> grup MENU·SUB·MODULE, chip NAMA
// Nilai dikirim sebagai input hidden bernama `name` (satu per key), sama
// seperti select multiple sebelumnya, jadi action server tidak berubah.

import { Check, Minus, Search } from "lucide-react";
import { useMemo, useState } from "react";

type Row = { label: string; sub?: string; cells: Map<string, string> };
type Group = { title: string; cols: string[]; rows: Row[] };

// Pecah key menjadi grup -> baris -> kolom. Key di luar pola masuk "Other".
function groupKeys(keys: string[], mode: "permit" | "format"): Group[] {
  const groups = new Map<
    string,
    { cols: Set<string>; rows: Map<string, Row> }
  >();
  const put = (
    g: string,
    rowKey: string,
    row: Omit<Row, "cells">,
    col: string,
    key: string,
  ) => {
    if (!groups.has(g)) groups.set(g, { cols: new Set(), rows: new Map() });
    const grp = groups.get(g)!;
    grp.cols.add(col);
    if (!grp.rows.has(rowKey))
      grp.rows.set(rowKey, { ...row, cells: new Map() });
    grp.rows.get(rowKey)!.cells.set(col, key);
  };
  for (const key of keys) {
    const p = key.split(":");
    if (p.length === 5) {
      if (mode === "permit")
        put(p[1], `${p[2]}:${p[3]}`, { label: p[2], sub: p[3] }, p[4], key);
      else put(`${p[1]} · ${p[2]}`, p[3], { label: p[3] }, p[4], key);
    } else put("OTHER", key, { label: key }, "ON", key);
  }
  return [...groups.entries()].map(([title, g]) => ({
    title,
    cols: [...g.cols],
    rows: [...g.rows.values()],
  }));
}

// Kotak centang tiga keadaan (semua / sebagian / tidak ada)
function Tick({
  state,
  onClick,
  label,
  small,
}: {
  state: "all" | "some" | "none";
  onClick: () => void;
  label: string;
  small?: boolean;
}) {
  return (
    <button
      type="button"
      role="checkbox"
      aria-checked={state === "all" ? true : state === "some" ? "mixed" : false}
      aria-label={label}
      title={label}
      onClick={onClick}
      className={`inline-flex shrink-0 cursor-pointer items-center justify-center rounded-md ring-1 duration-150 focus-visible:ring-2 focus-visible:ring-sky-600 focus-visible:outline-none ${
        small ? "h-5 w-5" : "h-6 w-6"
      } ${
        state === "none"
          ? "bg-white ring-slate-300 hover:ring-sky-600"
          : "bg-sky-800 text-white ring-sky-800 hover:bg-sky-700"
      }`}
    >
      {state === "all" && <Check className="h-3.5 w-3.5" strokeWidth={3} />}
      {state === "some" && <Minus className="h-3.5 w-3.5" strokeWidth={3} />}
    </button>
  );
}

export function KeyPicker({
  name,
  title,
  keys,
  value,
  onChange,
  mode,
}: {
  name: string; // nama input hidden (permits / formats)
  title: string;
  keys: string[]; // semua key yang tersedia
  value: string[]; // key terpilih
  onChange: (next: string[]) => void;
  mode: "permit" | "format";
}) {
  const [search, searchSet] = useState("");
  const chosen = useMemo(() => new Set(value), [value]);
  const groups = useMemo(() => {
    const q = search.trim().toUpperCase();
    return groupKeys(
      q ? keys.filter((k) => k.toUpperCase().includes(q)) : keys,
      mode,
    );
  }, [keys, search, mode]);
  // Key terpilih yang sudah tidak ada di daftar tetap dikirim (tidak hilang diam-diam)
  const orphan = value.filter((k) => !keys.includes(k));

  const stateOf = (list: string[]) => {
    const n = list.filter((k) => chosen.has(k)).length;
    return n === 0 ? "none" : n === list.length ? "all" : "some";
  };
  const toggle = (list: string[]) => {
    const next = new Set(chosen);
    if (stateOf(list) === "all") list.forEach((k) => next.delete(k));
    else list.forEach((k) => next.add(k));
    onChange(
      keys.filter((k) => next.has(k)).concat(orphan.filter((k) => next.has(k))),
    );
  };
  const visible = groups.flatMap((g) =>
    g.rows.flatMap((r) => [...r.cells.values()]),
  );

  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap items-center justify-between gap-2 px-1">
        <div className="text-sm font-medium">
          {title}{" "}
          <span className="font-normal text-slate-500">
            ({value.length} of {keys.length} selected)
          </span>
        </div>
        <div className="flex items-center gap-2">
          <label className="flex h-7 w-48 items-center gap-1.5 rounded-lg bg-white px-2 ring-1 ring-slate-200 focus-within:ring-2 focus-within:ring-sky-600">
            <Search className="h-3.5 w-3.5 text-slate-400" aria-hidden="true" />
            <input
              className="w-full min-w-0 bg-transparent text-xs outline-none"
              placeholder={`Search ${title.toLowerCase()}`}
              value={search}
              onChange={(e) => searchSet(e.target.value)}
              // jangan ikut memicu reset pesan form
              onKeyDown={(e) => e.key === "Enter" && e.preventDefault()}
            />
          </label>
          <button
            type="button"
            onClick={() => toggle(visible)}
            disabled={visible.length === 0}
            className="h-7 cursor-pointer rounded-lg bg-white px-2.5 text-xs font-semibold text-slate-700 ring-1 ring-slate-200 duration-150 enabled:hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {stateOf(visible) === "all" ? "Clear shown" : "Select shown"}
          </button>
        </div>
      </div>

      {value.map((k) => (
        <input key={k} type="hidden" name={name} value={k} />
      ))}

      <div className="flex max-h-80 flex-col gap-2 overflow-y-auto rounded-xl bg-white p-2 ring-1 ring-slate-200">
        {groups.length === 0 && (
          <div className="py-6 text-center text-xs text-slate-500">
            No {title.toLowerCase()} match &quot;{search}&quot;.
          </div>
        )}
        {groups.map((g) => {
          const all = g.rows.flatMap((r) => [...r.cells.values()]);
          return (
            <section
              key={g.title}
              className="rounded-lg bg-slate-50 p-2 ring-1 ring-slate-100"
            >
              <div className="mb-1.5 flex items-center gap-2">
                <Tick
                  state={stateOf(all)}
                  onClick={() => toggle(all)}
                  label={`All ${g.title}`}
                />
                <span className="text-xs font-bold tracking-wide text-slate-700">
                  {g.title}
                </span>
                <span className="text-[0.625rem] text-slate-500">
                  {all.filter((k) => chosen.has(k)).length}/{all.length}
                </span>
              </div>

              {mode === "permit" ? (
                <div className="overflow-x-auto">
                  <table className="w-full text-xs">
                    <thead>
                      <tr className="text-[0.625rem] text-slate-500">
                        <th className="py-1 pr-2 text-left font-semibold">
                          Item
                        </th>
                        {g.cols.map((c) => {
                          const col = g.rows.flatMap((r) =>
                            r.cells.get(c) ? [r.cells.get(c)!] : [],
                          );
                          return (
                            <th key={c} className="px-1 py-1 font-semibold">
                              <div className="flex flex-col items-center gap-1">
                                {c}
                                <Tick
                                  small
                                  state={stateOf(col)}
                                  onClick={() => toggle(col)}
                                  label={`All ${c} in ${g.title}`}
                                />
                              </div>
                            </th>
                          );
                        })}
                        <th className="px-1 py-1 font-semibold">Row</th>
                      </tr>
                    </thead>
                    <tbody>
                      {g.rows.map((r) => {
                        const row = [...r.cells.values()];
                        return (
                          <tr
                            key={`${r.label}:${r.sub}`}
                            className="border-t border-slate-200/70 hover:bg-white"
                          >
                            <td className="py-1 pr-2 font-medium text-slate-700">
                              {r.label}
                              {r.sub && r.sub !== "DATA" && (
                                <span className="ml-1 text-[0.625rem] font-normal text-slate-500">
                                  {r.sub}
                                </span>
                              )}
                            </td>
                            {g.cols.map((c) => {
                              const k = r.cells.get(c);
                              return (
                                <td key={c} className="px-1 py-1 text-center">
                                  {k ? (
                                    <Tick
                                      small
                                      state={chosen.has(k) ? "all" : "none"}
                                      onClick={() => toggle([k])}
                                      label={k}
                                    />
                                  ) : (
                                    <span
                                      className="text-slate-300"
                                      title="This permit does not exist"
                                    >
                                      –
                                    </span>
                                  )}
                                </td>
                              );
                            })}
                            <td className="px-1 py-1 text-center">
                              <Tick
                                small
                                state={stateOf(row)}
                                onClick={() => toggle(row)}
                                label={`All ${r.label}`}
                              />
                            </td>
                          </tr>
                        );
                      })}
                    </tbody>
                  </table>
                </div>
              ) : (
                <div className="flex flex-col gap-1.5">
                  {g.rows.map((r) => (
                    <div
                      key={r.label}
                      className="flex flex-wrap items-center gap-1"
                    >
                      {g.rows.length > 1 && (
                        <span className="w-full text-[0.625rem] font-semibold text-slate-500">
                          {r.label}
                        </span>
                      )}
                      {[...r.cells.entries()].map(([c, k]) => {
                        const on = chosen.has(k);
                        return (
                          <button
                            key={k}
                            type="button"
                            role="checkbox"
                            aria-checked={on}
                            title={k}
                            onClick={() => toggle([k])}
                            className={`inline-flex cursor-pointer items-center gap-1 rounded-md px-2 py-1 text-xs font-semibold ring-1 duration-150 ${
                              on
                                ? "bg-sky-800 text-white ring-sky-800 hover:bg-sky-700"
                                : "bg-white text-slate-600 ring-slate-300 hover:ring-sky-600"
                            }`}
                          >
                            {on && (
                              <Check className="h-3 w-3" strokeWidth={3} />
                            )}
                            {c === "ON" ? k : c}
                          </button>
                        );
                      })}
                    </div>
                  ))}
                </div>
              )}
            </section>
          );
        })}
      </div>
      {orphan.length > 0 && (
        <div className="px-1 text-[0.625rem] text-amber-700">
          Kept {orphan.length} selected key(s) no longer in the list:{" "}
          {orphan.join(", ")}
        </div>
      )}
    </div>
  );
}
