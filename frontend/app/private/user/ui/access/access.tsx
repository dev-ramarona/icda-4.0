"use client";

// "Your access": apa yang boleh dilakukan & dilihat user yang login.
//   - Kepala: nama, role, dan ringkasan (jumlah permit/format, cakupan data)
//   - 3 panel sama tinggi (scroll di dalam): Permits dikelompokkan per
//     menu / sub, Formats dengan field sebagai chip, Data scope sebagai
//     kalimat ("Region is one of ...").
// Gaya sama dengan kartu & panel lain (AssetLayoutFix, AssetStatus).

import { AssetLayoutFix } from "@/assets/layout";
import AssetLayoutGrid from "@/assets/layout";
import { AssetStatus } from "@/assets/status";
import {
  FileSliders,
  Filter,
  KeyRound,
  LucideIcon,
  Search,
  ShieldCheck,
  X,
} from "lucide-react";
import { ReactNode, useState } from "react";
import { filtersType, infoType, permitsType } from "../../models/model";
import { ContainsSearch } from "../../utils/search";

const fmt = (v: number) => new Intl.NumberFormat("en-US").format(v);
const FIELD_LIMIT = 8;

// Nama field filter yang mudah dibaca
const FIELD_LABEL: Record<string, string> = {
  region: "Region",
  airline_operating: "Airline",
  departure: "Origin",
  route_operating: "Route",
};

export default function Access({
  userInfo,
  namefull,
  superPermit,
  superFormat,
}: {
  userInfo: infoType;
  namefull?: string;
  superPermit: boolean;
  superFormat: boolean;
}) {
  // Filter "All" dari backend = tanpa batasan
  const filters = userInfo.filters.filter(
    (f) => f.field && f.field.toLowerCase() !== "all",
  );

  // Permit dikelompokkan per menu / sub
  const groups = new Map<string, permitsType[]>();
  for (const p of userInfo.permits) {
    const k = `${p.menu} / ${p.sub}`;
    groups.set(k, [...(groups.get(k) ?? []), p]);
  }

  return (
    <AssetLayoutGrid label="Your access">
      {/* Kepala: identitas & ringkasan */}
      <AssetLayoutFix className="h-fit w-full">
        <div className="flex flex-col items-center gap-3 p-1 text-center md:flex-row md:justify-between md:text-left">
          <div className="flex items-center gap-2">
            <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-sky-100 text-sky-800">
              <ShieldCheck className="h-5 w-5" />
            </span>
            <div className="text-left">
              <div className="text-base font-semibold text-slate-800">
                {namefull || userInfo.title || userInfo.role}
              </div>
              <div className="text-xs text-slate-500">
                Role <b>{userInfo.title || userInfo.role}</b>
                {userInfo.title && (
                  <span className="font-mono text-slate-400">
                    {" "}
                    · {userInfo.role}
                  </span>
                )}
              </div>
            </div>
          </div>
          <div className="flex flex-wrap justify-center gap-2 text-xs">
            <Chip>
              <b>{superPermit ? "All" : fmt(userInfo.permits.length)}</b>{" "}
              permits
            </Chip>
            <Chip>
              <b>{superFormat ? "All" : fmt(userInfo.formats.length)}</b>{" "}
              formats
            </Chip>
            <AssetStatus
              status={filters.length ? "warning" : "good"}
              label={
                filters.length
                  ? `Data limited by ${filters.length} rule${filters.length > 1 ? "s" : ""}`
                  : "All data"
              }
            />
          </div>
        </div>
      </AssetLayoutFix>

      <div className="grid grid-cols-1 gap-3 lg:grid-cols-3">
        <AccessPanel
          title="Permits"
          note="What you can do, grouped by menu"
          icon={KeyRound}
          count={userInfo.permits.length}
          badge={superPermit ? "Super access: every permit" : undefined}
          items={[...groups.entries()]}
          match={([, list], q) => list.some((p) => ContainsSearch(p, q))}
          render={([group, list], q) => (
            <section key={group}>
              <h4 className="sticky top-0 z-1 bg-slate-100 px-1 pb-1 text-[0.6875rem] font-semibold tracking-wide text-slate-500 uppercase">
                {group}
              </h4>
              <ul className="flex flex-col gap-1">
                {list
                  .filter((p) => ContainsSearch(p, q))
                  .map((p) => (
                    <li
                      key={p.key}
                      className="flex items-start justify-between gap-2 rounded-lg bg-white px-2.5 py-2 ring-1 ring-slate-200"
                    >
                      <div className="min-w-0">
                        <div className="text-sm font-medium text-slate-700">
                          {p.title || p.key}
                        </div>
                        <div className="truncate font-mono text-[0.625rem] text-slate-400">
                          {p.key}
                        </div>
                      </div>
                      <span className="shrink-0 rounded-md bg-sky-50 px-1.5 py-0.5 text-[0.625rem] font-semibold text-sky-800 ring-1 ring-sky-200">
                        {p.action || p.method}
                      </span>
                    </li>
                  ))}
              </ul>
            </section>
          )}
        />
        <AccessPanel
          title="Formats"
          note="Columns you see in tables and downloads"
          icon={FileSliders}
          count={userInfo.formats.length}
          badge={superFormat ? "Super access: every format" : undefined}
          items={userInfo.formats}
          match={(f, q) => ContainsSearch(f, q)}
          render={(f) => <FormatItem key={f.key} format={f} />}
        />
        <AccessPanel
          title="Data scope"
          note="Which rows you can see"
          icon={Filter}
          count={filters.length}
          items={filters}
          match={(f, q) => ContainsSearch(f, q)}
          empty={
            <div className="flex flex-col items-center gap-2 py-6 text-center">
              <AssetStatus status="good" label="No restriction" />
              <p className="text-sm text-slate-500">
                You can see data of every region, airline and route.
              </p>
            </div>
          }
          render={(f, _, i) => <ScopeItem key={i} filter={f} />}
        />
      </div>
    </AssetLayoutGrid>
  );
}

function Chip({ children }: { children: ReactNode }) {
  return (
    <span className="rounded-lg bg-white px-2.5 py-1 text-slate-600 ring-1 ring-slate-200">
      {children}
    </span>
  );
}

// Panel sama tinggi dengan judul, jumlah, pencarian, dan isi yang di-scroll
function AccessPanel<T>({
  title,
  note,
  icon: Icon,
  count,
  badge,
  items,
  match,
  render,
  empty,
}: {
  title: string;
  note: string;
  icon: LucideIcon;
  count: number;
  badge?: string;
  items: T[];
  match: (item: T, q: string) => boolean;
  render: (item: T, q: string, index: number) => ReactNode;
  empty?: ReactNode;
}) {
  const [q, setQ] = useState("");
  const shown = q ? items.filter((i) => match(i, q)) : items;
  return (
    <AssetLayoutFix className="min-w-0">
      <div className="flex h-96 flex-col gap-2 lg:h-112">
        <div className="flex items-start justify-between gap-2">
          <div className="flex min-w-0 items-center gap-2">
            <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-sky-100 text-sky-800">
              <Icon className="h-4 w-4" />
            </span>
            <div className="min-w-0">
              <div className="text-sm font-semibold text-slate-700">
                {title}{" "}
                <span className="font-normal text-slate-400">
                  ({fmt(count)})
                </span>
              </div>
              <div className="truncate text-xs text-slate-500">{note}</div>
            </div>
          </div>
        </div>
        {badge && (
          <div className="rounded-lg bg-sky-50 px-2.5 py-1.5 text-xs font-semibold text-sky-900 ring-1 ring-sky-200">
            {badge}
          </div>
        )}
        {items.length > 0 && (
          <label className="flex h-8 items-center gap-1.5 rounded-lg bg-white px-2 ring-1 ring-slate-200">
            <Search className="h-3.5 w-3.5 shrink-0 text-slate-400" />
            <input
              value={q}
              onChange={(e) => setQ(e.target.value)}
              placeholder={`Search ${title.toLowerCase()}...`}
              aria-label={`Search ${title.toLowerCase()}`}
              className="w-full bg-transparent text-sm outline-none"
            />
            {q && (
              <button
                type="button"
                onClick={() => setQ("")}
                aria-label="Clear search"
                className="cursor-pointer rounded p-0.5 text-slate-400 hover:bg-slate-100"
              >
                <X className="h-3.5 w-3.5" />
              </button>
            )}
          </label>
        )}
        <div className="flex min-h-0 flex-1 flex-col gap-2 overflow-auto pr-1">
          {items.length === 0 ? (
            (empty ?? (
              <p className="py-6 text-center text-sm text-slate-500">
                Nothing assigned
              </p>
            ))
          ) : shown.length === 0 ? (
            <p className="py-6 text-center text-sm text-slate-500">No match</p>
          ) : (
            shown.map((item, i) => render(item, q, i))
          )}
        </div>
      </div>
    </AssetLayoutFix>
  );
}

// Satu format: judul, letak (menu / sub / module), field sebagai chip
function FormatItem({ format }: { format: infoType["formats"][number] }) {
  const [all, setAll] = useState(false);
  const fields = format.fields ?? [];
  const shown = all ? fields : fields.slice(0, FIELD_LIMIT);
  return (
    <div className="rounded-lg bg-white px-2.5 py-2 ring-1 ring-slate-200">
      <div className="flex items-start justify-between gap-2">
        <div className="min-w-0">
          <div className="text-sm font-medium text-slate-700">
            {format.title || format.key}
          </div>
          <div className="truncate font-mono text-[0.625rem] text-slate-400">
            {format.key}
          </div>
        </div>
        <span className="shrink-0 rounded-md bg-slate-100 px-1.5 py-0.5 text-[0.625rem] font-semibold text-slate-600">
          {[format.menu, format.sub, format.module].filter(Boolean).join(" / ")}
        </span>
      </div>
      {fields.length > 0 && (
        <div className="flex flex-wrap gap-1 pt-1.5">
          {shown.map((f) => (
            <span
              key={f}
              className="rounded bg-slate-100 px-1.5 py-0.5 font-mono text-[0.625rem] text-slate-600"
            >
              {f}
            </span>
          ))}
          {fields.length > FIELD_LIMIT && (
            <button
              type="button"
              onClick={() => setAll((a) => !a)}
              className="cursor-pointer rounded px-1.5 py-0.5 text-[0.625rem] font-semibold text-sky-800 hover:bg-sky-50"
            >
              {all ? "Show less" : `+${fields.length - FIELD_LIMIT} more`}
            </button>
          )}
        </div>
      )}
    </div>
  );
}

// Satu aturan cakupan data sebagai kalimat
function ScopeItem({ filter }: { filter: filtersType }) {
  const out = filter.operator?.toLowerCase() === "out";
  const values = (filter.value ?? []).filter(Boolean);
  return (
    <div className="rounded-lg bg-white px-2.5 py-2 ring-1 ring-slate-200">
      <div className="text-sm text-slate-700">
        <b>{FIELD_LABEL[filter.field] ?? filter.field}</b>{" "}
        {out ? "is not any of" : "is one of"}
      </div>
      <div className="flex flex-wrap gap-1 pt-1.5">
        {values.map((v) => (
          <span
            key={v}
            className={`rounded px-1.5 py-0.5 text-[0.6875rem] font-semibold ${
              out
                ? "bg-rose-50 text-rose-800 ring-1 ring-rose-200"
                : "bg-sky-50 text-sky-800 ring-1 ring-sky-200"
            }`}
          >
            {v.replace(/^REG /, "")}
          </span>
        ))}
      </div>
    </div>
  );
}
