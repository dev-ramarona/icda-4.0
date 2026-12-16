"use client";

// Panel Pending errors halaman Process: filter, download CSV, ceklis, dan
// perbaikan per baris / sekaligus.
//   Retry        proses ulang penuh lewat Sabre (Manifest dan error lain)
//   Flight hour  flight hour saja dari Sabre (flight hour missing / ≠ block time)
//   Recheck      cek ulang dari master di database, tanpa Sabre, semua tanggal
//                (block time, flight hour, region)
//   Ignore       tandai diabaikan
// Tombol hanya aktif untuk error yang cocok; sisanya dilewati backend dengan alasan.
//   Master       buka tabel master yang perlu dilengkapi (Region, Block Time,
//                Flight Hour) dengan form baris itu langsung terbuka

import { useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import {
  CheckCheck,
  Clock,
  Database,
  DatabaseZap,
  EyeOff,
  LucideIcon,
  RotateCcw,
  X,
} from "lucide-react";
import { AssetPanel, AssetSegment } from "@/assets/panel";
import { AssetFilterSelect } from "@/assets/select";
import { AssetDownload } from "@/assets/download";
import { AssetPortal } from "@/assets/portal";
import { AssetDataTable, DataColumn } from "@/assets/table";
import { HandleQueryReplace } from "@/lib/query";
import { fmtYymmdd } from "@/lib/kpi";
import { DIVISION, ERPART } from "@/lib/psglst";
import { ActionIssueFix } from "@/app/private/flight/handlers/issues-action";
import {
  ActionProcessRefresh,
  ActionPsglstStatus,
} from "../../handlers/action";
import {
  BTN_DARK,
  BTN_LIGHT,
  BTN_SMALL,
  DateField,
  daysAgoIso,
  fmtTimeup,
  isoToYymmdd,
} from "./parts";
import {
  FixAction,
  FixResult,
  PsglstConfig,
  PsglstErrlog,
  PsglstJob,
} from "../../models/process";

const ACTIONS: Record<
  FixAction,
  { label: string; icon: LucideIcon; tone: string; help: string }
> = {
  retry: {
    label: "Retry",
    icon: RotateCcw,
    tone: "text-sky-800 ring-sky-200 hover:bg-sky-50",
    help: "Full reprocess from Sabre, one flight after another.",
  },
  flhour: {
    label: "Flight hour",
    icon: Clock,
    tone: "text-violet-800 ring-violet-200 hover:bg-violet-50",
    help: "Gets only the flight hour from Sabre, then compares it with the block time.",
  },
  dtbase: {
    label: "Recheck",
    icon: DatabaseZap,
    tone: "text-emerald-800 ring-emerald-200 hover:bg-emerald-50",
    help: "Reads the master data again (Block Time, Flight Hour, Region) and updates the flight. No Sabre, any date.",
  },
  ignore: {
    label: "Ignore",
    icon: EyeOff,
    tone: "text-slate-600 ring-slate-200 hover:bg-slate-50",
    help: "Marks the error as ignored. It comes back only if a later process finds it again.",
  },
};
const ORDER: FixAction[] = ["retry", "flhour", "dtbase", "ignore"];

// Aksi yang cocok per jenis error
function actionsOf(r: PsglstErrlog): FixAction[] {
  switch (r.erpart) {
    case "blockc":
    case "flhour":
      return ["flhour", "dtbase", "ignore"];
    case "blockt":
    case "provnc":
      return ["dtbase", "ignore"];
    default:
      return ["retry", "ignore"];
  }
}

// Error yang diperbaiki di master: tabel tujuan + key baris (form Edit kalau
// barisnya ada, Create terisi key kalau belum ada)
function masterOf(
  r: PsglstErrlog,
): { sub: string; label: string; eq: Record<string, string> } | null {
  switch (r.erpart) {
    case "provnc":
      return r.routfl
        ? { sub: "REGION", label: "Region", eq: { routfl: r.routfl } }
        : null;
    case "blockt":
    case "blockc":
      return r.routfl
        ? {
            sub: "BLOCKTIME",
            label: "Block time",
            eq: { routfl: r.routfl, plntyp: r.plntyp ?? "" },
          }
        : null;
    case "flhour":
      return r.routfl && r.flnbfl
        ? {
            sub: "FLIGHTHOUR",
            label: "Flight hour",
            eq: { airlfl: r.airlfl, flnbfl: r.flnbfl, routfl: r.routfl },
          }
        : null;
  }
  return null;
}

function masterHref(r: PsglstErrlog, sub: string, eq: Record<string, string>) {
  const q = new URLSearchParams();
  for (const [k, v] of Object.entries(eq)) if (v) q.set(`eq_${k}`, v);
  q.set("open", "1");
  q.set("from", "errors");
  q.set("ep", r.erpart);
  return `/private/master/${sub.toLowerCase()}?${q}`;
}

const flightOf = (r: PsglstErrlog) =>
  r.flnbfl ? `${r.airlfl}${r.flnbfl}` : r.airlfl || "-";

export default function ErrorsPanel({
  canRun,
  masterSubs,
  divisions,
  config,
  running,
  date,
  allDates,
  erpart,
  division,
  parts,
  errlog,
  errlogTotal,
  onJob,
}: {
  canRun: boolean;
  masterSubs: string[];
  divisions: string[] | null;
  config: PsglstConfig;
  running: boolean;
  date: string;
  allDates: boolean;
  erpart: string;
  division: string;
  parts: { _id: string; count: number }[];
  errlog: PsglstErrlog[];
  errlogTotal: number;
  onJob: (s: PsglstJob) => void;
}) {
  const router = useRouter();
  const [queryReplace] = HandleQueryReplace();

  // Pilihan dikosongkan setiap data berganti (filter / setelah perbaikan)
  const [picked, pickedSet] = useState<Set<string>>(new Set());
  const [seen, seenSet] = useState(errlog);
  if (seen !== errlog) {
    seenSet(errlog);
    pickedSet(new Set());
  }
  const [ask, askSet] = useState<{ action: FixAction; keys: string[] } | null>(
    null,
  );
  const [busy, busySet] = useState<string>(""); // prmkey / "bulk" yang sedang dikirim
  const [result, resultSet] = useState<FixResult | null>(null);

  // Penanggung jawab error tanpa permit proses: hanya divisinya
  const handles = (r: PsglstErrlog) =>
    canRun || !!divisions?.includes(r.erdvsn);
  const canAct = canRun || (divisions?.length ?? 0) > 0;
  const oldest = isoToYymmdd(daysAgoIso(config.maxdays));
  const can = (r: PsglstErrlog, a: FixAction) => {
    if (!handles(r) || !actionsOf(r).includes(a)) return false;
    if (a === "retry" || a === "flhour")
      return (
        !running &&
        config.ready &&
        config.airlines.includes(r.airlfl) &&
        r.datefl >= oldest
      );
    return true;
  };
  const why = (r: PsglstErrlog, a: FixAction) =>
    (a === "retry" || a === "flhour") && r.datefl < oldest
      ? `Sabre keeps data up to H-${config.maxdays}; use Recheck or Ignore`
      : (a === "retry" || a === "flhour") && running
        ? "Another process is running"
        : ACTIONS[a].help;

  const pickable = errlog.filter(handles);
  const pickedRows = errlog.filter((r) => picked.has(r.prmkey));
  const allPicked =
    pickable.length > 0 && pickable.every((r) => picked.has(r.prmkey));
  const toggle = (key: string) =>
    pickedSet((prev) => {
      const next = new Set(prev);
      if (next.has(key)) next.delete(key);
      else next.add(key);
      return next;
    });

  const send = async (action: FixAction, keys: string[], by: string) => {
    askSet(null);
    busySet(by);
    resultSet(null);
    const out = await ActionIssueFix(keys, action);
    busySet("");
    resultSet(out);
    if (out.error) return;
    if (out.jobid) {
      const s = await ActionPsglstStatus();
      if (s) onJob(s); // halaman mem-poll status sampai selesai lalu refresh
      return;
    }
    await ActionProcessRefresh();
    router.refresh();
  };
  // Recheck satu baris langsung jalan (tanpa Sabre); lainnya dikonfirmasi
  const onRow = (r: PsglstErrlog, a: FixAction) =>
    a === "dtbase"
      ? send(a, [r.prmkey], r.prmkey)
      : askSet({ action: a, keys: [r.prmkey] });
  const onBulk = (a: FixAction) =>
    askSet({
      action: a,
      keys: pickedRows.filter((r) => can(r, a)).map((r) => r.prmkey),
    });

  const byKey = new Map(errlog.map((r) => [r.prmkey, r]));
  const askRows = ask ? ask.keys.map((k) => byKey.get(k)!).filter(Boolean) : [];
  const askFlights = new Set(
    askRows.map((r) => `${r.datefl}|${r.airlfl}|${r.depart}|${r.flnbfl}`),
  ).size;

  const columns: DataColumn<PsglstErrlog>[] = [
    ...(canAct
      ? [
          {
            key: "pick",
            title: "",
            sortable: false,
            render: (r: PsglstErrlog) => (
              <input
                type="checkbox"
                className="h-4 w-4 cursor-pointer accent-sky-700 disabled:cursor-not-allowed"
                checked={picked.has(r.prmkey)}
                disabled={!handles(r)}
                onChange={() => toggle(r.prmkey)}
                aria-label={`Select ${ERPART[r.erpart] ?? r.erpart} ${flightOf(r)}`}
              />
            ),
          } as DataColumn<PsglstErrlog>,
        ]
      : []),
    {
      key: "erpart",
      title: "Problem",
      render: (r) => (
        <div>
          <div className="font-semibold">{ERPART[r.erpart] ?? r.erpart}</div>
          <div className="text-[0.625rem] text-slate-400">{r.prmkey}</div>
        </div>
      ),
    },
    {
      key: "erdvsn",
      title: "Division",
      render: (r) => DIVISION[r.erdvsn] ?? r.erdvsn,
    },
    { key: "datefl", title: "Date", render: (r) => fmtYymmdd(r.datefl) },
    { key: "flight", title: "Flight", render: flightOf },
    {
      key: "routfl",
      title: "Route",
      render: (r) => r.routfl || r.depart || "-",
    },
    {
      key: "detail",
      title: "Detail",
      render: (r) =>
        [
          r.paxdif && `pax ${r.paxdif}`,
          r.flstat && `status ${r.flstat}`,
          r.plntyp && `aircraft ${r.plntyp}`,
          r.erpart === "blockc" &&
            `${r.flhour?.toFixed(2)} h vs ${r.blockt?.toFixed(2)} h`,
        ]
          .filter(Boolean)
          .join(" · ") || "-",
    },
    { key: "timeup", title: "Logged", render: (r) => fmtTimeup(r.timeup) },
    ...(canAct || masterSubs.length > 0
      ? [
          {
            key: "act",
            title: "Action",
            sortable: false,
            render: (r: PsglstErrlog) => (
              <div className="flex gap-1.5">
                {canAct &&
                  actionsOf(r).map((a) => {
                    const A = ACTIONS[a];
                    return (
                      <button
                        key={a}
                        type="button"
                        title={why(r, a)}
                        disabled={!can(r, a) || !!busy}
                        onClick={() => onRow(r, a)}
                        className={`${BTN_SMALL} bg-white ${A.tone}`}
                      >
                        <A.icon
                          className={`h-3.5 w-3.5 ${busy === r.prmkey ? "animate-spin" : ""}`}
                        />
                        {A.label}
                      </button>
                    );
                  })}
                {(() => {
                  const m = masterOf(r);
                  if (!m || !masterSubs.includes(m.sub)) return null;
                  return (
                    <Link
                      href={masterHref(r, m.sub, m.eq)}
                      title={`Open master ${m.label} for ${Object.values(m.eq).filter(Boolean).join(" ")}, then come back and Recheck`}
                      className={`${BTN_SMALL} bg-white text-amber-800 ring-amber-200 hover:bg-amber-50`}
                    >
                      <Database className="h-3.5 w-3.5" />
                      {m.label}
                    </Link>
                  );
                })()}
              </div>
            ),
          } as DataColumn<PsglstErrlog>,
        ]
      : []),
  ];

  const resultRows = (result?.results ?? []).filter(
    (o) => o.status !== "Clear" && o.status !== "Ignore",
  );

  return (
    <AssetPanel
      title="Pending errors"
      note={`${errlogTotal} pending${erpart ? ` · ${ERPART[erpart] ?? erpart}` : ""}${division ? ` · ${DIVISION[division] ?? division}` : ""} · ${allDates ? "all dates" : fmtYymmdd(isoToYymmdd(date))}${errlogTotal > errlog.length ? ` · showing the latest ${errlog.length}, CSV has all` : ""}`}
      action={
        <div className="flex flex-wrap items-center justify-center gap-2">
          <AssetFilterSelect
            label="Problem"
            highlight
            value={erpart}
            onChange={(v) => queryReplace({ ep: v })}
            options={[
              ["", "All problems"],
              ...parts.map((p): [string, string] => [
                p._id,
                `${ERPART[p._id] ?? p._id} (${p.count})`,
              ]),
              ...(erpart && !parts.some((p) => p._id === erpart)
                ? ([[erpart, `${ERPART[erpart] ?? erpart} (0)`]] as [
                    string,
                    string,
                  ][])
                : []),
            ]}
          />
          {(divisions === null || divisions.length > 1) && (
            <AssetFilterSelect
              label="Division"
              highlight
              value={division}
              onChange={(v) => queryReplace({ dv: v })}
              options={[
                ["", "All divisions"],
                ...(divisions ?? ["SLSRPT", "MNFEST"]).map(
                  (d): [string, string] => [d, DIVISION[d] ?? d],
                ),
              ]}
            />
          )}
          <AssetSegment
            label="Date"
            showLabel
            value={allDates ? "all" : "one"}
            options={[
              ["one", "One date"],
              ["all", "All dates"],
            ]}
            onChange={(v) =>
              queryReplace({ d: v === "all" ? "all" : daysAgoIso(1) })
            }
          />
          {!allDates && (
            <DateField
              label="Error log date"
              className="w-40"
              value={date}
              max={daysAgoIso(0)}
              onChange={(v) => v && queryReplace({ d: v })}
            />
          )}
          <div className="h-6 w-px bg-slate-300" aria-hidden />
          <AssetDownload
            target="process-errlog"
            disabled={errlogTotal === 0}
            params={{
              datefl: allDates ? undefined : isoToYymmdd(date),
              erpart,
              erdvsn: division,
            }}
          />
        </div>
      }
    >
      {/* Bar pilihan: aksi sekaligus untuk baris yang dicentang */}
      {canAct && errlog.length > 0 && (
        <div className="mb-3 flex flex-wrap items-center gap-2 rounded-xl bg-white p-2 ring-1 ring-slate-200">
          <label className="flex h-9 cursor-pointer items-center gap-2 rounded-lg px-2 text-sm font-semibold text-slate-700 hover:bg-slate-50">
            <input
              type="checkbox"
              className="h-4 w-4 cursor-pointer accent-sky-700"
              checked={allPicked}
              onChange={() =>
                pickedSet(
                  allPicked
                    ? new Set()
                    : new Set(pickable.map((r) => r.prmkey)),
                )
              }
            />
            Select all shown ({pickable.length})
          </label>
          <span
            className={`rounded-full px-2.5 py-1 text-xs font-semibold ${picked.size ? "bg-sky-100 text-sky-800" : "bg-slate-100 text-slate-500"}`}
          >
            {picked.size} selected
          </span>
          <div className="h-6 w-px bg-slate-300" aria-hidden />
          {ORDER.map((a) => {
            const A = ACTIONS[a];
            const n = pickedRows.filter((r) => can(r, a)).length;
            return (
              <button
                key={a}
                type="button"
                title={A.help}
                disabled={n === 0 || !!busy}
                onClick={() => onBulk(a)}
                className={`${BTN_SMALL} bg-white ${A.tone}`}
              >
                <A.icon
                  className={`h-3.5 w-3.5 ${busy === "bulk" ? "animate-spin" : ""}`}
                />
                {A.label}
                {picked.size > 0 && (
                  <span className="rounded-full bg-slate-100 px-1.5 text-[0.625rem] text-slate-600">
                    {n}
                  </span>
                )}
              </button>
            );
          })}
          {picked.size > 0 && (
            <button
              type="button"
              onClick={() => pickedSet(new Set())}
              className={`${BTN_SMALL} ml-auto bg-white text-slate-500 ring-slate-200 hover:bg-slate-50`}
            >
              <X className="h-3.5 w-3.5" /> Clear selection
            </button>
          )}
        </div>
      )}

      {/* Hasil perbaikan terakhir */}
      {result && (
        <div
          role="status"
          className={`mb-3 rounded-xl p-3 text-sm ring-1 ${result.error ? "bg-red-50 text-red-700 ring-red-200" : "bg-white text-slate-700 ring-slate-200"}`}
        >
          <div className="flex items-start justify-between gap-3">
            <div className="font-semibold">
              {result.error
                ? result.error
                : result.jobid
                  ? `${ACTIONS[result.action!].label} started for ${result.started} ${result.action === "retry" ? "flight(s)" : "error(s)"}. Progress is shown in Status above.`
                  : [
                      result.count?.Clear && `${result.count.Clear} clear`,
                      result.count?.Ignore && `${result.count.Ignore} ignored`,
                      result.count?.Pending &&
                        `${result.count.Pending} still pending`,
                      result.count?.Skip && `${result.count.Skip} skipped`,
                    ]
                      .filter(Boolean)
                      .join(" · ") ||
                    result.message ||
                    "Done"}
            </div>
            <button
              type="button"
              aria-label="Close"
              onClick={() => resultSet(null)}
              className="cursor-pointer rounded p-1 text-slate-400 hover:bg-slate-100"
            >
              <X className="h-4 w-4" />
            </button>
          </div>
          {resultRows.length > 0 && (
            <ul className="mt-2 flex max-h-40 flex-col gap-1 overflow-auto text-xs">
              {resultRows.slice(0, 50).map((o) => {
                const r = byKey.get(o.prmkey);
                return (
                  <li key={o.prmkey} className="flex gap-2">
                    <span
                      className={`shrink-0 font-semibold ${o.status === "Pending" ? "text-amber-700" : "text-slate-500"}`}
                    >
                      {o.status}
                    </span>
                    <span className="text-slate-600">
                      {r
                        ? `${ERPART[r.erpart] ?? r.erpart} ${flightOf(r)} ${r.routfl || ""} ${fmtYymmdd(r.datefl)}`
                        : o.prmkey}
                      {o.note && ` — ${o.note}`}
                    </span>
                  </li>
                );
              })}
            </ul>
          )}
        </div>
      )}

      <AssetDataTable
        rows={errlog}
        columns={columns}
        rowKey={(r) => r.prmkey}
        selected={(r) => picked.has(r.prmkey)}
        empty="No pending errors for this filter."
        card={{
          title: (r) => ERPART[r.erpart] ?? r.erpart,
          meta: (r) => r.prmkey,
        }}
      />

      {/* Konfirmasi aksi */}
      {ask && (
        <AssetPortal>
          <div
            className="fixed inset-0 z-60 flex items-center justify-center bg-slate-900/40 p-3"
            role="dialog"
            aria-modal="true"
            aria-label={`${ACTIONS[ask.action].label} errors`}
          >
            <div className="w-full max-w-md rounded-xl bg-slate-100 p-4 ring ring-white">
              <div className="text-lg font-semibold text-slate-700">
                {ACTIONS[ask.action].label} {ask.keys.length} error
                {ask.keys.length > 1 ? "s" : ""}?
              </div>
              <div className="mt-1 text-sm text-slate-600">
                {ACTIONS[ask.action].help}
              </div>
              <ul className="mt-3 flex flex-col gap-1 text-xs text-slate-600">
                {ask.action === "retry" && (
                  <li>
                    {askFlights} run{askFlights > 1 ? "s" : ""} (errors of the
                    same flight share one run).
                  </li>
                )}
                {(ask.action === "retry" || ask.action === "flhour") && (
                  <li>
                    Uses one Sabre job; other processes wait until it ends.
                  </li>
                )}
                {picked.size > ask.keys.length && ask.keys.length > 1 && (
                  <li>
                    {picked.size - ask.keys.length} selected error(s) do not fit
                    this action and are left as they are.
                  </li>
                )}
              </ul>
              {askRows.length <= 5 && (
                <ul className="mt-3 flex flex-col gap-1 rounded-lg bg-white p-2 text-xs text-slate-600 ring-1 ring-slate-200">
                  {askRows.map((r) => (
                    <li key={r.prmkey}>
                      {ERPART[r.erpart] ?? r.erpart} · {flightOf(r)} {r.routfl}{" "}
                      · {fmtYymmdd(r.datefl)}
                    </li>
                  ))}
                </ul>
              )}
              <div className="mt-4 flex justify-end gap-2">
                <button
                  type="button"
                  className={BTN_LIGHT}
                  onClick={() => askSet(null)}
                >
                  Cancel
                </button>
                <button
                  type="button"
                  className={BTN_DARK}
                  autoFocus
                  onClick={() =>
                    send(
                      ask.action,
                      ask.keys,
                      ask.keys.length === 1 ? ask.keys[0] : "bulk",
                    )
                  }
                >
                  {(() => {
                    const I =
                      ask.action === "ignore"
                        ? CheckCheck
                        : ACTIONS[ask.action].icon;
                    return <I className="h-4 w-4" />;
                  })()}
                  {ACTIONS[ask.action].label}
                </button>
              </div>
            </div>
          </div>
        </AssetPortal>
      )}
    </AssetPanel>
  );
}
