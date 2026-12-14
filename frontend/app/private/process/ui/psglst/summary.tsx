"use client";

// Summary manifest (mnfest_mnfsmr): insight Manifest membaca summary ini.
// Diperbarui otomatis setelah proses psglst. Tombol di sini mengisi tanggal
// yang belum lengkap (default), atau membangun ulang semua tanggal.

import { useEffect, useState, useTransition } from "react";
import { useRouter } from "next/navigation";
import { History, RefreshCw } from "lucide-react";
import { AssetPanel } from "@/assets/panel";
import { AssetStatus } from "@/assets/status";
import { fmtYymmdd } from "@/lib/kpi";
import { ActionMnfsmrRun, ActionMnfsmrStatus } from "../../handlers/action";
import { MnfsmrStatus } from "../../models/process";
import { BTN_DARK, BTN_LIGHT, fmtIso } from "./parts";

const nf = new Intl.NumberFormat("en-US");

export default function SummaryPanel({
  canRun,
  data,
}: {
  canRun: boolean;
  data: MnfsmrStatus | null;
}) {
  const router = useRouter();
  const [, startTransition] = useTransition();
  const [info, infoSet] = useState(data);
  const [seen, seenSet] = useState(data);
  if (data !== seen) {
    seenSet(data);
    infoSet(data);
  }
  const job = info?.status;
  const running = !!job?.running;
  const [error, errorSet] = useState("");
  const [busy, busySet] = useState(false);
  const [notice, noticeSet] = useState("");

  useEffect(() => {
    if (!running) return;
    const id = setInterval(async () => {
      const s = await ActionMnfsmrStatus();
      if (!s) return;
      infoSet(s);
      if (!s.status.running) {
        clearInterval(id);
        startTransition(() => router.refresh());
      }
    }, 3000);
    return () => clearInterval(id);
  }, [running, router]);

  // missing: hanya tanggal yang belum dibangun / datanya berubah.
  // Rebuild semua hanya kalau diminta (mis. setelah aturan summary berubah).
  const run = async (missing: boolean) => {
    if (
      !missing &&
      !window.confirm(
        "Rebuild the manifest summary for EVERY flight date, including dates that are already built? Use this only when the summary rules changed. It runs in the background and can take about an hour.",
      )
    )
      return;
    errorSet("");
    noticeSet("");
    busySet(true);
    const res = await ActionMnfsmrRun(missing);
    busySet(false);
    if (res.error) errorSet(res.error);
    if (res.nothing)
      noticeSet("Every flight date is already built. Nothing to do.");
    if (res.status && info) infoSet({ ...info, status: res.status });
  };

  const result = job?.result;
  const pct = job?.totday ? (job.dayfin / job.totday) * 100 : 0;
  const built = info?.totday ?? 0;
  const latest = info?.logs?.[0]?.datefl ?? 0;

  return (
    <AssetPanel
      title="Manifest summary"
      note="Updates by itself after each process run. Build missing dates fills only dates that are not built yet or whose passenger data changed since."
      action={
        <AssetStatus
          status={
            running
              ? "warning"
              : result === "Done"
                ? "good"
                : result
                  ? "critical"
                  : "none"
          }
          label={running ? "Building" : result || "Not run here"}
        />
      }
    >
      <div className="flex flex-col gap-3">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <span className="text-sm text-slate-600">
            {built
              ? `${nf.format(built)} flight dates built, ${fmtYymmdd(info!.oldest)} – ${fmtYymmdd(latest)}`
              : "No summary yet."}
          </span>
          {canRun && (
            <div className="flex flex-wrap items-center gap-2">
              <button
                type="button"
                className={BTN_DARK}
                onClick={() => run(true)}
                disabled={running || busy}
                title="Build only dates that are not built yet or whose data changed"
              >
                <RefreshCw
                  className={`h-4 w-4 ${running || busy ? "animate-spin" : ""}`}
                />
                Build missing dates
              </button>
              <button
                type="button"
                className={BTN_LIGHT}
                onClick={() => run(false)}
                disabled={running || busy}
                title="Rebuild every date, also the ones already built"
              >
                <History className="h-4 w-4" />
                Rebuild all dates
              </button>
            </div>
          )}
        </div>

        {notice && (
          <div
            role="status"
            className="rounded-lg bg-emerald-50 p-2 text-xs text-emerald-800 ring-1 ring-emerald-200"
          >
            {notice}
          </div>
        )}
        {error && (
          <div
            role="status"
            className="rounded-lg bg-red-50 p-2 text-xs text-red-700 ring-1 ring-red-200"
          >
            {error}
          </div>
        )}

        {job?.startd && (
          <div className="flex flex-col gap-1.5">
            <div className="flex flex-wrap justify-between gap-2 text-xs font-semibold text-slate-600">
              <span>
                {job.mode === "missing"
                  ? "Missing dates · "
                  : job.mode === "full"
                    ? "All dates · "
                    : ""}
                {fmtYymmdd(job.datefr)} – {fmtYymmdd(job.dateto)}
                {job.datenw ? `, last done ${fmtYymmdd(job.datenw)}` : ""}
              </span>
              <span>
                {job.dayfin} / {job.totday} days
                {running
                  ? ""
                  : job.finshd
                    ? `, finished ${fmtIso(job.finshd)}`
                    : ""}
                {job.updtby ? ` by ${job.updtby}` : ""}
              </span>
            </div>
            <div
              className="h-2 w-full overflow-hidden rounded-full bg-slate-200"
              role="progressbar"
              aria-label="Manifest summary build progress"
              aria-valuenow={Math.round(pct)}
              aria-valuemin={0}
              aria-valuemax={100}
            >
              <div
                className={`h-full rounded-full duration-500 ${running ? "animate-pulse bg-sky-600" : result === "Done" ? "bg-emerald-600" : "bg-red-600"}`}
                style={{ width: `${Math.max(2, pct)}%` }}
              />
            </div>
            {(job.outlrs ?? 0) > 0 && (
              <div className="rounded-lg bg-amber-50 p-2 text-xs text-amber-900 ring-1 ring-amber-200">
                {nf.format(job.outlrs ?? 0)} passengers had an unusual revenue
                amount (above the limit per passenger). It is set to 0 for now,
                the original value is kept, and they are listed in Revenue Error
                to fix.
              </div>
            )}
            {job.errmsg && (
              <div className="rounded-lg bg-red-50 p-2 text-xs text-red-700 ring-1 ring-red-200">
                {job.errmsg}
              </div>
            )}
          </div>
        )}
      </div>
    </AssetPanel>
  );
}
