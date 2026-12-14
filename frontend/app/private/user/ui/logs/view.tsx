"use client";

// Activity log: siapa melakukan apa, kapan, dan hasilnya. Read-only.
// Filter tanggal (maks 31 hari), action, menu, username (klik nama di
// tabel) dan cari. Download memakai filter yang sama.

import { AssetDownload } from "@/assets/download";
import { AssetInput, AssetSelect } from "@/assets/input";
import AssetLayoutGrid from "@/assets/layout";
import { AssetBusy } from "@/assets/loading";
import AssetPagination from "@/assets/pagination";
import { AssetStatus } from "@/assets/status";
import { AssetDataTable } from "@/assets/table";
import { AssetToolbar } from "@/assets/toolbar";
import { HandleQueryReplace } from "@/lib/query";
import { CalendarDays, Filter, LayoutGrid } from "lucide-react";
import {
  LOG_ACTIONS,
  logChangeType,
  logsType,
  queryLogType,
} from "../../models/model";

// 20261204145024 -> 2026-12-04 14:50:24
const timeText = (t: number) => {
  const s = String(t);
  if (s.length !== 14) return s;
  return `${s.slice(0, 4)}-${s.slice(4, 6)}-${s.slice(6, 8)} ${s.slice(8, 10)}:${s.slice(10, 12)}:${s.slice(12, 14)}`;
};
const valueText = (v: unknown) =>
  v === undefined || v === null
    ? "-"
    : Array.isArray(v)
      ? v
          .map((x) => (typeof x === "object" ? JSON.stringify(x) : String(x)))
          .join(", ")
      : typeof v === "object"
        ? JSON.stringify(v)
        : String(v);

// Warna aksi: ubah data = kuning, gagal = merah, sisanya netral
const ACTION_STYLE: Record<string, string> = {
  LOGIN_FAILED: "bg-red-50 text-red-800 ring-red-200",
  CREATE: "bg-amber-50 text-amber-900 ring-amber-200",
  UPDATE: "bg-amber-50 text-amber-900 ring-amber-200",
  DELETE: "bg-red-50 text-red-800 ring-red-200",
  PASSWORD: "bg-amber-50 text-amber-900 ring-amber-200",
  DOWNLOAD: "bg-sky-50 text-sky-900 ring-sky-200",
};

export default function LogsView({
  rows,
  total,
  error,
  querys,
  canDownload,
}: {
  rows: logsType[];
  total: number;
  error?: string;
  querys: queryLogType;
  canDownload: boolean;
}) {
  const [replace, waiting] = HandleQueryReplace();
  const filterParams = {
    search: querys.search,
    date_start: querys.date_start,
    date_end: querys.date_end,
    username: querys.username,
    action: querys.action,
    menu: querys.menu,
    issue: querys.issue,
  };
  const chips = [
    ...(querys.issue
      ? [
          {
            key: "issue",
            label: "Showing only failed logins",
            onRemove: () => replace({ issue: "", page: "" }),
          },
        ]
      : []),
    ...(querys.username
      ? [
          {
            key: "username",
            label: `User: ${querys.username}`,
            onRemove: () => replace({ username: "", page: "" }),
          },
        ]
      : []),
  ];

  return (
    <AssetLayoutGrid label="Activity log">
      <AssetBusy busy={waiting} className="flex flex-col gap-3">
        <AssetToolbar
          search={{
            value: querys.search,
            placeholder: "Search by username, role, sub, target, path or IP...",
            onSearch: (v) => replace({ search: v, page: "" }),
          }}
          chips={chips}
          actions={
            canDownload && (
              <AssetDownload target="user-log" params={filterParams} />
            )
          }
        >
          <div className="flex flex-wrap items-center gap-2">
            <AssetInput
              className="h-9 w-40 md:h-8"
              titleHide={true}
              queryKey="date_start"
              titleInput="From"
              typeData="date"
              queryVal={querys.date_start}
              action={(e) => replace({ date_start: e.target.value, page: "" })}
            >
              <CalendarDays className="w-4 text-slate-400" />
            </AssetInput>
            <AssetInput
              className="h-9 w-40 md:h-8"
              titleHide={true}
              queryKey="date_end"
              titleInput="To"
              typeData="date"
              queryVal={querys.date_end}
              action={(e) => replace({ date_end: e.target.value, page: "" })}
            >
              <CalendarDays className="w-4 text-slate-400" />
            </AssetInput>
            <AssetSelect
              className="h-9 w-44 md:h-8"
              titleHide={true}
              queryKey="action"
              titleInput="Action"
              selectVal={["ALL", ...LOG_ACTIONS]}
              queryVal={querys.action || "ALL"}
              needQuery={true}
              resetQuery={{ page: null }}
            >
              <Filter className="w-4 text-slate-400" />
            </AssetSelect>
            <AssetSelect
              className="h-9 w-36 md:h-8"
              titleHide={true}
              queryKey="menu"
              titleInput="Menu"
              selectVal={["ALL", "FLIGHT", "MASTER", "USER"]}
              queryVal={querys.menu || "ALL"}
              needQuery={true}
              resetQuery={{ page: null }}
            >
              <LayoutGrid className="w-4 text-slate-400" />
            </AssetSelect>
          </div>
        </AssetToolbar>

        <AssetDataTable
          rows={rows}
          rowKey={(r, i) => `${r.time}-${r.username}-${i}`}
          empty={error || "No activity in this period."}
          height="max-h-150"
          first={{
            title: "time",
            render: (r) => (
              <span className="font-mono text-xs whitespace-nowrap">
                {timeText(r.time)}
              </span>
            ),
          }}
          columns={[
            {
              key: "username",
              title: "user",
              render: (r) => (
                <button
                  type="button"
                  className="cursor-pointer text-left font-semibold text-sky-800 hover:underline"
                  onClick={() => replace({ username: r.username, page: "" })}
                  title="Show only this user"
                >
                  {r.username || "-"}
                  {r.role && (
                    <span className="block text-[0.625rem] font-normal text-slate-500">
                      {r.role}
                    </span>
                  )}
                </button>
              ),
            },
            {
              key: "action",
              title: "action",
              render: (r) => (
                <span
                  className={`rounded-md px-1.5 py-0.5 text-[0.625rem] font-semibold whitespace-nowrap ring-1 ${
                    ACTION_STYLE[r.action] ??
                    "bg-white text-slate-700 ring-slate-200"
                  }`}
                >
                  {r.action}
                </span>
              ),
            },
            {
              key: "page",
              title: "where",
              render: (r) => (
                <span className="text-xs whitespace-nowrap">
                  {[r.menu, r.sub, r.module].filter(Boolean).join(" › ") || "-"}
                </span>
              ),
            },
            {
              key: "target",
              title: "target",
              render: (r) => <span className="text-xs">{r.target || "-"}</span>,
            },
            {
              key: "changes",
              title: "changes",
              render: (r) => <Changes changes={r.changes} />,
            },
            {
              key: "params",
              title: "filters",
              render: (r) => (
                <span className="block max-w-60 text-[0.625rem] break-words text-slate-600">
                  {r.params
                    ? Object.entries(r.params)
                        .map(([k, v]) => `${k}=${v}`)
                        .join(" · ")
                    : "-"}
                </span>
              ),
            },
            {
              key: "result",
              title: "result",
              render: (r) => (
                <AssetStatus
                  size="xs"
                  status={
                    r.result < 300
                      ? "good"
                      : r.result < 500
                        ? "warning"
                        : "critical"
                  }
                  label={String(r.result)}
                />
              ),
            },
            {
              key: "ip",
              title: "ip",
              render: (r) => (
                <span className="font-mono text-xs">{r.ip || "-"}</span>
              ),
            },
            {
              key: "duration_ms",
              title: "ms",
              align: "right",
              render: (r) => <span className="text-xs">{r.duration_ms}</span>,
            },
          ]}
        />

        <AssetPagination
          currentPage={querys.page || 1}
          limit={querys.limit || 25}
          total={total}
          queryKey="page"
        />
      </AssetBusy>
    </AssetLayoutGrid>
  );
}

// Perubahan data: "field: lama → baru"
function Changes({ changes }: { changes?: logChangeType[] }) {
  if (!changes || changes.length === 0)
    return <span className="text-slate-400">-</span>;
  return (
    <div className="flex max-w-80 flex-col gap-1">
      {changes.map((c) => (
        <span
          key={c.field}
          className="rounded-md bg-white px-1.5 py-0.5 text-[0.625rem] break-words ring-1 ring-slate-200"
        >
          <span className="font-semibold">{c.field}</span>:{" "}
          {c.old !== undefined && (
            <>
              <span className="text-red-700 line-through">
                {valueText(c.old)}
              </span>{" "}
              →{" "}
            </>
          )}
          <span className="text-green-800">{valueText(c.new)}</span>
        </span>
      ))}
    </div>
  );
}
