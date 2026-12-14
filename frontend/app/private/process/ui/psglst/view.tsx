"use client";

import { AssetPortal } from "@/assets/portal";
import { DIVISION, ERPART } from "@/lib/psglst";

// Halaman proses Passenger List (psglst): form jalankan proses, status
// berjalan (dipoll tiap 3 detik), error log Pending (retry / ignore), dan
// riwayat proses per tanggal.

import { useEffect, useState, useTransition } from "react";
import { useRouter } from "next/navigation";
import { EyeOff, Plane, PlaneTakeoff, Play, RotateCcw } from "lucide-react";
import { AssetPanel, AssetSegment } from "@/assets/panel";
import { AssetFilterSelect } from "@/assets/select";
import { AssetField, FIELD_TEXT } from "@/assets/field";
import { AssetStatus } from "@/assets/status";
import { AssetDataTable, DataColumn } from "@/assets/table";
import { HandleQueryReplace } from "@/lib/query";
import { fmtYymmdd } from "@/lib/kpi";
import {
  BTN_DARK,
  BTN_LIGHT,
  BTN_SMALL,
  DateField,
  daysAgoIso,
  Fact,
  fmtIso,
  fmtTimeup,
  isoToYymmdd,
  LABEL,
} from "./parts";
import {
  ActionProcessRefresh,
  ActionPsglstRun,
  ActionPsglstStatus,
} from "../../handlers/action";
import { ActionIssueRun } from "@/app/private/flight/handlers/issues-action";
import SummaryPanel from "./summary";
import {
  MnfsmrStatus,
  PsglstActlog,
  PsglstConfig,
  PsglstErrlog,
  PsglstJob,
  PsglstParams,
} from "../../models/process";

// Penjelasan singkat tiap jenis error (erpart) dari proses lama

export default function PsglstView({
  canRun,
  date,
  allDates,
  erpart,
  division,
  parts,
  divisions,
  config,
  status,
  errlog,
  errlogTotal,
  actlog,
  summary,
  error,
}: {
  canRun: boolean;
  date: string;
  allDates: boolean; // Pending errors semua tanggal
  erpart: string; // filter jenis error ("" = semua)
  division: string; // filter divisi ("" = semua yang boleh)
  parts: { _id: string; count: number }[]; // jumlah per jenis (pilihan filter)
  divisions: string[] | null; // divisi yang ditangani user (null = semua)
  config: PsglstConfig;
  status: PsglstJob | null;
  errlog: PsglstErrlog[];
  errlogTotal: number;
  actlog: PsglstActlog[];
  summary: MnfsmrStatus | null;
  error: string;
}) {
  const router = useRouter();
  const [queryReplace] = HandleQueryReplace();
  const [, startTransition] = useTransition();

  // Status job: dari server saat render, lalu dipoll selama berjalan
  const [job, jobSet] = useState<PsglstJob | null>(status);
  const [seenStatus, seenStatusSet] = useState(status);
  if (status !== seenStatus) {
    seenStatusSet(status);
    jobSet(status);
  }
  const running = !!job?.running;

  // Form
  const airlines = config.airlines;
  const [form, formSet] = useState({
    date,
    airlfl: airlines.length === 1 ? airlines[0] : "",
    depart: "",
    flnbfl: "",
    worker: 0,
  });
  const [confirm, confirmSet] = useState<PsglstParams | null>(null);
  const [message, messageSet] = useState<{ ok: boolean; text: string } | null>(
    null,
  );
  const [busy, busySet] = useState(false);

  // Poll status tiap 3 detik selama proses berjalan
  useEffect(() => {
    if (!running) return;
    const id = setInterval(async () => {
      const s = await ActionPsglstStatus();
      if (!s) return;
      jobSet(s);
      if (!s.running) {
        clearInterval(id);
        await ActionProcessRefresh();
        startTransition(() => router.refresh());
      }
    }, 3000);
    return () => clearInterval(id);
  }, [running, router]);

  const autoWorker = (p: { depart: string; flnbfl: string }) =>
    p.flnbfl
      ? 1
      : p.depart
        ? Math.min(3, config.maxsession)
        : config.maxsession;

  const askRun = (extra?: Partial<PsglstParams>) => {
    messageSet(null);
    const p: PsglstParams = {
      datefl: isoToYymmdd(form.date),
      airlfl: form.airlfl,
      depart: form.depart,
      flnbfl: form.flnbfl,
      worker: form.worker,
      prmkey: "",
      erignr: "",
      ...extra,
    };
    if (!p.worker) p.worker = autoWorker(p);
    confirmSet(p);
  };

  const doRun = async () => {
    if (!confirm) return;
    busySet(true);
    const res = await ActionPsglstRun(confirm);
    busySet(false);
    confirmSet(null);
    if (res.error) {
      messageSet({ ok: false, text: res.error });
      if (res.status) jobSet(res.status);
      return;
    }
    if (res.status) jobSet(res.status);
    messageSet({ ok: true, text: "Process started" });
  };

  // Retry / ignore satu error log: proses ulang cakupan error itu saja
  const retryParams = (row: PsglstErrlog, ignore: boolean) => {
    const p = {
      datefl: row.datefl,
      airlfl: row.airlfl,
      depart: row.depart || (row.routfl ?? "").slice(0, 3),
      flnbfl: row.flnbfl ?? "",
    };
    askRun({
      ...p,
      worker: autoWorker(p),
      prmkey: ignore ? "" : row.prmkey,
      erignr: ignore ? row.prmkey : "",
    });
  };
  // Penanggung jawab error tanpa permit proses: Retry / Ignore divisinya
  const handles = (row: PsglstErrlog) =>
    canRun || !!divisions?.includes(row.erdvsn);
  const issueRun = async (row: PsglstErrlog, ignore: boolean) => {
    if (
      !window.confirm(
        `${ignore ? "Ignore" : "Retry"} ${ERPART[row.erpart] ?? row.erpart} for ${row.airlfl}${row.flnbfl ?? ""} ${fmtYymmdd(row.datefl)}? Only this error's scope is processed again.`,
      )
    )
      return;
    messageSet(null);
    const out = await ActionIssueRun(row.prmkey, ignore);
    messageSet(
      out.error
        ? { ok: false, text: out.error }
        : { ok: true, text: `${ignore ? "Ignore" : "Retry"} started` },
    );
    const s = await ActionPsglstStatus();
    if (s) jobSet(s);
  };
  const onRetry = (row: PsglstErrlog, ignore: boolean) =>
    canRun ? retryParams(row, ignore) : issueRun(row, ignore);
  // blockt tidak terikat airline/flight: diperbaiki di Master > Block Time
  const canRetry = (row: PsglstErrlog) =>
    handles(row) &&
    !running &&
    row.erpart !== "blockt" &&
    !!row.airlfl &&
    row.datefl >= isoToYymmdd(daysAgoIso(config.maxdays));

  const columns: DataColumn<PsglstErrlog>[] = [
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
    {
      key: "flight",
      title: "Flight",
      render: (r) => (r.flnbfl ? `${r.airlfl}${r.flnbfl}` : r.airlfl || "-"),
    },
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
          r.erpart === "blockc" && `${r.flhour} h vs ${r.blockt} h`,
        ]
          .filter(Boolean)
          .join(" · ") || "-",
    },
    { key: "timeup", title: "Logged", render: (r) => fmtTimeup(r.timeup) },
    ...(canRun || (divisions?.length ?? 0) > 0
      ? [
          {
            key: "act",
            title: "Action",
            sortable: false,
            render: (r: PsglstErrlog) =>
              r.erpart === "blockt" ? (
                <span className="text-xs text-slate-400">
                  Fix in Master › Block Time
                </span>
              ) : (
                <div className="flex gap-1.5">
                  <button
                    type="button"
                    disabled={!canRetry(r)}
                    onClick={() => onRetry(r, false)}
                    className={`${BTN_SMALL} bg-white text-sky-800 ring-sky-200 hover:bg-sky-50`}
                  >
                    <RotateCcw className="h-3.5 w-3.5" /> Retry
                  </button>
                  <button
                    type="button"
                    disabled={!canRetry(r)}
                    onClick={() => onRetry(r, true)}
                    className={`${BTN_SMALL} bg-white text-slate-600 ring-slate-200 hover:bg-slate-50`}
                  >
                    <EyeOff className="h-3.5 w-3.5" /> Ignore
                  </button>
                </div>
              ),
          } as DataColumn<PsglstErrlog>,
        ]
      : []),
  ];

  const result = job?.result;
  const resultStatus = running
    ? "warning"
    : result === "Done"
      ? "good"
      : result
        ? "critical"
        : "none";
  const resultLabel = running ? "Running" : result || "Never run";

  return (
    <div className="flex flex-col gap-3 p-3">
      {error && (
        <div className="rounded-xl bg-red-50 p-3 text-sm text-red-700 ring-1 ring-red-200">
          {error}
        </div>
      )}
      {!config.ready && (
        <div className="rounded-xl bg-amber-50 p-3 text-sm text-amber-800 ring-1 ring-amber-200">
          Sabre credentials are not set on the backend (SABRE_PCC,
          SABRE_USERNAME, SABRE_PASSWORD). The process cannot run yet.
        </div>
      )}

      <div className="grid grid-cols-1 gap-3 lg:grid-cols-2">
        {/* Form */}
        <AssetPanel
          title="Run process"
          note={`Airline allowed: ${airlines.join(", ") || "-"} · max ${config.maxsession} Sabre sessions · flight date up to H-${config.maxdays}`}
        >
          <form
            className="grid grid-cols-2 gap-3"
            onSubmit={(e) => {
              e.preventDefault();
              askRun();
            }}
          >
            <DateField
              formLabel="Flight date"
              className="col-span-2 sm:col-span-1"
              value={form.date}
              max={daysAgoIso(0)}
              min={daysAgoIso(config.maxdays)}
              required
              disabled={!canRun}
              onChange={(v) => formSet({ ...form, date: v })}
            />
            <AssetField
              kind="select"
              icon={<Plane />}
              label="Airline"
              className="col-span-2 sm:col-span-1"
              disabled={!canRun || airlines.length <= 1}
            >
              <select
                className={`${FIELD_TEXT} cursor-pointer`}
                value={form.airlfl}
                disabled={!canRun || airlines.length <= 1}
                onChange={(e) => formSet({ ...form, airlfl: e.target.value })}
              >
                {airlines.length > 1 && (
                  <option value="">All ({airlines.join(", ")})</option>
                )}
                {airlines.map((a) => (
                  <option key={a} value={a}>
                    {a}
                  </option>
                ))}
              </select>
            </AssetField>
            <AssetField
              icon={<PlaneTakeoff />}
              label="Departure (optional)"
              disabled={!canRun}
            >
              <input
                className={FIELD_TEXT}
                value={form.depart}
                placeholder="All airports"
                maxLength={3}
                disabled={!canRun}
                onChange={(e) =>
                  formSet({
                    ...form,
                    depart: e.target.value.toUpperCase().replace(/[^A-Z]/g, ""),
                  })
                }
              />
            </AssetField>
            <AssetField
              kind="number"
              label="Flight number (optional)"
              disabled={!canRun}
            >
              <input
                className={FIELD_TEXT}
                value={form.flnbfl}
                placeholder="All flights"
                inputMode="numeric"
                maxLength={5}
                disabled={!canRun}
                onChange={(e) =>
                  formSet({
                    ...form,
                    flnbfl: e.target.value.replace(/[^0-9]/g, ""),
                  })
                }
              />
            </AssetField>
            <label className="col-span-2 flex flex-col gap-1">
              <span className={LABEL}>Sabre sessions</span>
              <div className="flex flex-wrap gap-1.5">
                {[
                  0,
                  ...Array.from({ length: config.maxsession }, (_, i) => i + 1),
                ].map((n) => (
                  <button
                    key={n}
                    type="button"
                    disabled={!canRun}
                    aria-pressed={form.worker === n}
                    onClick={() => formSet({ ...form, worker: n })}
                    className={`h-9 min-w-12 cursor-pointer rounded-lg px-3 text-sm font-semibold ring-1 duration-200 ${
                      form.worker === n
                        ? "bg-sky-800 text-white ring-sky-800"
                        : "bg-white text-slate-600 ring-slate-200 hover:bg-slate-50"
                    }`}
                  >
                    {n === 0 ? `Auto (${autoWorker(form)})` : n}
                  </button>
                ))}
              </div>
            </label>
            <div className="col-span-2 flex flex-wrap items-center gap-3">
              <button
                type="submit"
                className={BTN_DARK}
                disabled={
                  !canRun ||
                  running ||
                  !config.ready ||
                  !form.date ||
                  form.date < daysAgoIso(config.maxdays) ||
                  form.date > daysAgoIso(0)
                }
              >
                <Play className="h-4 w-4" /> Run
              </button>
              {!canRun && (
                <span className="text-xs text-slate-500">
                  You can view this page but cannot run the process.
                </span>
              )}
              {message && (
                <span
                  role="status"
                  className={`text-sm font-semibold ${message.ok ? "text-emerald-700" : "text-red-700"}`}
                >
                  {message.text}
                </span>
              )}
            </div>
          </form>
        </AssetPanel>

        {/* Status */}
        <AssetPanel
          title="Status"
          note={job?.jobid ? `Job ${job.jobid.slice(0, 8)}` : undefined}
          action={<AssetStatus status={resultStatus} label={resultLabel} />}
        >
          {!job?.jobid ? (
            <div className="flex h-32 items-center justify-center text-sm text-slate-500">
              No process has run since the backend started.
            </div>
          ) : (
            <div className="flex flex-col gap-3">
              <div>
                <div className="flex justify-between text-sm font-semibold text-slate-600">
                  <span>
                    {running
                      ? `Processing ${job.airlfl || "…"}`
                      : `Finished ${fmtIso(job.finshd)}`}
                  </span>
                  <span>{job.progress.toFixed(1)}%</span>
                </div>
                <div
                  className="mt-1 h-3 w-full overflow-hidden rounded-full bg-slate-200"
                  role="progressbar"
                  aria-valuenow={job.progress}
                  aria-valuemin={0}
                  aria-valuemax={100}
                >
                  <div
                    className={`h-full rounded-full duration-500 ${running ? "animate-pulse bg-sky-600" : result === "Done" ? "bg-emerald-600" : "bg-red-600"}`}
                    style={{ width: `${Math.max(2, job.progress)}%` }}
                  />
                </div>
              </div>
              <dl className="grid grid-cols-2 gap-x-3 gap-y-2 text-sm sm:grid-cols-3">
                <Fact k="Flight date" v={fmtYymmdd(job.params.datefl)} />
                <Fact
                  k="Scope"
                  v={[
                    job.params.airlfl || "all airlines",
                    job.params.depart || "all airports",
                    job.params.flnbfl ? `flight ${job.params.flnbfl}` : "",
                  ]
                    .filter(Boolean)
                    .join(" · ")}
                />
                <Fact k="Sessions" v={String(job.params.worker)} />
                <Fact k="Flights" v={`${job.flndone} / ${job.flntotl}`} />
                <Fact k="Started" v={fmtIso(job.startd)} />
                <Fact k="By" v={job.params.updtby || "-"} />
                {!running && (
                  <Fact k="Pending errors" v={String(job.pending)} />
                )}
                {job.dbfail > 0 && (
                  <Fact k="DB write failed" v={String(job.dbfail)} warn />
                )}
                {job.params.prmkey && <Fact k="Retry" v={job.params.prmkey} />}
                {job.params.erignr && <Fact k="Ignore" v={job.params.erignr} />}
              </dl>
              {job.errmsg && (
                <div className="rounded-lg bg-red-50 p-2 text-xs text-red-700 ring-1 ring-red-200">
                  {job.errmsg}
                </div>
              )}
              {job.smrsts && (
                <div
                  className={`text-xs font-semibold ${job.smrsts.includes("not updated") ? "text-red-700" : "text-slate-600"}`}
                >
                  {job.smrsts}
                </div>
              )}
              {job.flnfail.length > 0 && (
                <div className="text-xs text-red-700">
                  Skipped after an internal error: {job.flnfail.join(", ")}
                </div>
              )}
            </div>
          )}
        </AssetPanel>
      </div>

      {/* Error log */}
      <AssetPanel
        title="Pending errors"
        note={`${errlogTotal} pending${erpart ? ` · ${ERPART[erpart] ?? erpart}` : ""}${division ? ` · ${DIVISION[division] ?? division}` : ""} · ${allDates ? "all dates" : fmtYymmdd(isoToYymmdd(date))}. Retry reprocesses only that error's scope (last ${config.maxdays} days).`}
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
          </div>
        }
      >
        <AssetDataTable
          rows={errlog}
          columns={columns}
          rowKey={(r) => r.prmkey}
          empty="No pending errors for this date."
          card={{
            title: (r) => ERPART[r.erpart] ?? r.erpart,
            meta: (r) => r.prmkey,
          }}
        />
      </AssetPanel>

      {/* Riwayat */}
      <AssetPanel
        title="Recent runs"
        note="Last result per flight date (psglst_logact)"
        action={
          <button
            type="button"
            className={BTN_LIGHT}
            onClick={() => startTransition(() => router.refresh())}
          >
            Refresh
          </button>
        }
      >
        {actlog.length === 0 ? (
          <div className="flex h-20 items-center justify-center text-sm text-slate-500">
            No runs yet.
          </div>
        ) : (
          <div className="grid grid-cols-2 gap-2 sm:grid-cols-4 lg:grid-cols-6">
            {actlog.map((a) => (
              <button
                key={a.datefl}
                type="button"
                onClick={() =>
                  queryReplace({
                    d: `20${String(a.datefl).slice(0, 2)}-${String(a.datefl).slice(2, 4)}-${String(a.datefl).slice(4, 6)}`,
                  })
                }
                className={`flex cursor-pointer flex-col items-start gap-1 rounded-xl bg-white p-2.5 text-left ring-1 duration-200 hover:-translate-y-0.5 hover:shadow-md ${
                  isoToYymmdd(date) === a.datefl
                    ? "ring-2 ring-sky-700"
                    : "ring-slate-200"
                }`}
              >
                <span className="text-sm font-semibold text-slate-700">
                  {fmtYymmdd(a.datefl)}
                </span>
                <AssetStatus
                  size="xs"
                  status={a.statdt === "Clear" ? "good" : "warning"}
                  label={a.statdt || "-"}
                />
                <span className="text-[0.625rem] text-slate-400">
                  {fmtTimeup(a.timeup)}
                </span>
              </button>
            ))}
          </div>
        )}
      </AssetPanel>

      {/* Summary manifest: isi semua tanggal lama, sekali setelah deploy */}
      <SummaryPanel canRun={canRun} data={summary} />

      {/* Konfirmasi */}
      {confirm && (
        <AssetPortal>
          <div
            className="fixed inset-0 z-60 flex items-center justify-center bg-slate-900/40 p-3"
            role="dialog"
            aria-modal="true"
            aria-label="Confirm process"
          >
            <div className="w-full max-w-md rounded-xl bg-slate-100 p-4 ring ring-white">
              <div className="text-lg font-semibold text-slate-700">
                {confirm.erignr
                  ? "Ignore this error?"
                  : confirm.prmkey
                    ? "Retry this error?"
                    : "Run process?"}
              </div>
              <div className="mt-1 text-xs text-slate-500">
                Data for this scope is written to the database and replaces the
                previous result.
              </div>
              <dl className="mt-3 grid grid-cols-2 gap-2 text-sm">
                <Fact k="Flight date" v={fmtYymmdd(confirm.datefl)} />
                <Fact k="Airline" v={confirm.airlfl || airlines.join(", ")} />
                <Fact k="Departure" v={confirm.depart || "All airports"} />
                <Fact k="Flight" v={confirm.flnbfl || "All flights"} />
                <Fact k="Sabre sessions" v={String(confirm.worker)} />
                {(confirm.prmkey || confirm.erignr) && (
                  <Fact k="Error" v={confirm.prmkey || confirm.erignr} />
                )}
              </dl>
              <div className="mt-4 flex justify-end gap-2">
                <button
                  type="button"
                  className={BTN_LIGHT}
                  onClick={() => confirmSet(null)}
                  disabled={busy}
                >
                  Cancel
                </button>
                <button
                  type="button"
                  className={BTN_DARK}
                  onClick={doRun}
                  disabled={busy}
                  autoFocus
                >
                  <Play className="h-4 w-4" /> {busy ? "Starting…" : "Run"}
                </button>
              </div>
            </div>
          </div>
        </AssetPortal>
      )}
    </div>
  );
}
