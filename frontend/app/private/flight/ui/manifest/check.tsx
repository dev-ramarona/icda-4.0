"use client";

import { AssetPortal } from "@/assets/portal";
import { openDatePicker } from "@/assets/date";

// Pemeriksaan kasus manifest per kupon (docs/flight/09-manifest-check.md).
// Tab Surcharge, kasus Suspect: berat bagasi penumpang > koli x 32 kg.
//
// Alur: admin mengisi BAGTAG, SIGN, STAFF NAME, COMMENT, REGION, SENT EMAIL
// (STATION = 3 huruf pertama SIGN) -> station mengisi SETTLEMENT + bukti
// (status P) -> admin menetapkan C, atau NC dengan alasan.
//
// Isi: dashboard angka (C / P / NC, per station), tabel kupon dengan kolom
// sheet surcharge, dialog satu kupon (isian admin, settlement + upload
// station, riwayat), dan upload CSV untuk admin.

import { AssetDownload } from "@/assets/download";
import { AssetLayoutFix } from "@/assets/layout";
import { AssetLoadingMini } from "@/assets/loading";
import { AssetPanel } from "@/assets/panel";
import { AssetDataTable } from "@/assets/table";
import { STATUS_COLOR } from "@/lib/kpi";
import {
  FileText,
  FileUp,
  Mail,
  Paperclip,
  Save,
  Search,
  Send,
  Trash2,
  X,
} from "lucide-react";
import { useRouter } from "next/navigation";
import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  useTransition,
} from "react";
import {
  ActionManifestCheckCase,
  ActionManifestCheckCases,
  ActionManifestCheckFileDelete,
  ActionManifestCheckSave,
  ActionManifestCheckSubmit,
  ActionManifestCheckUpload,
} from "../../handlers/manifest-action";
import {
  ManifestCheck,
  ManifestCheckCases,
  ManifestCheckEdit,
  ManifestCheckHistory,
  ManifestCheckRow,
  ManifestCheckStatus,
  ManifestCheckUpload,
  ManifestQuery,
} from "../../models/manifest";
import { fmtDate, ymdToDate } from "../revenue/lib";

const nf = new Intl.NumberFormat("en-US");
const pf = new Intl.NumberFormat("en-US", { maximumFractionDigits: 1 });
const pct = (a: number, b: number) => (b > 0 ? (a / b) * 100 : 0);

export const CHECK_LABEL: Record<ManifestCheckStatus, string> = {
  C: "Clear",
  P: "Process",
  NC: "Not clear",
};
const CHECK_TONE: Record<ManifestCheckStatus, string> = {
  C: STATUS_COLOR.good,
  P: STATUS_COLOR.warning,
  NC: STATUS_COLOR.critical,
};
const CHECK_RING: Record<ManifestCheckStatus, string> = {
  C: "bg-green-50 text-green-800 ring-green-200",
  P: "bg-amber-50 text-amber-900 ring-amber-200",
  NC: "bg-red-50 text-red-800 ring-red-200",
};

const BTN =
  "flex h-8 cursor-pointer items-center justify-center gap-1.5 rounded-lg px-3 text-xs font-semibold whitespace-nowrap duration-200 disabled:cursor-not-allowed disabled:opacity-50";
const BTN_DARK = `${BTN} bg-sky-800 text-white hover:bg-sky-900`;
const BTN_LIGHT = `${BTN} bg-white text-slate-700 ring-1 ring-slate-200 hover:bg-slate-50`;
const INPUT =
  "h-8 w-full rounded-lg bg-white px-2.5 text-sm text-slate-800 ring-1 ring-slate-200 outline-none focus:ring-2 focus:ring-sky-600 disabled:bg-slate-50 disabled:text-slate-500";
const LABEL = "flex flex-col gap-1 text-xs font-semibold text-slate-600";

const FILE_ACCEPT = ".jpg,.jpeg,.png,.pdf,.txt,.msg,.eml";
const FILE_MAX = 2 * 1024 * 1024;

// ------------------------------------------------------------
// Format
// ------------------------------------------------------------

const ymd = (v?: number) => (v ? fmtDate(ymdToDate(v)) : "-");
// YYMMDDhhmm -> "09 Dec 2026 14:47"
function fmtStamp(v?: number) {
  const s = String(v ?? "");
  if (!/^\d{10}$/.test(s)) return "-";
  return `${ymd(Number(s.slice(0, 6)))} ${s.slice(6, 8)}:${s.slice(8, 10)}`;
}
const fmtMonth = (v: number) =>
  v
    ? `20${String(v).padStart(4, "0").slice(0, 2)}-${String(v % 100).padStart(2, "0")}`
    : "-";
const fmtCoupon = (v: number) => (v ? `C${String(v).padStart(2, "0")}` : "-");
const fmtSize = (v: number) =>
  v >= 1024 * 1024
    ? `${pf.format(v / 1024 / 1024)} MB`
    : `${nf.format(Math.ceil(v / 1024))} KB`;
// YYMMDD -> yyyy-mm-dd (input date)
const ymdIso = (v: number) => {
  if (!v) return "";
  const s = String(v).padStart(6, "0");
  return `20${s.slice(0, 2)}-${s.slice(2, 4)}-${s.slice(4, 6)}`;
};
const fileUrl = (id: string) => `/private/manifest-file/${id}?tab=SURCHARGE`;

export function CheckBadge({ status }: { status: ManifestCheckStatus }) {
  return (
    <span
      className={`inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 text-[0.625rem] font-semibold whitespace-nowrap ring-1 ${CHECK_RING[status]}`}
    >
      <span
        className="h-1.5 w-1.5 rounded-full"
        style={{ background: CHECK_TONE[status] }}
        aria-hidden="true"
      />
      {status} · {CHECK_LABEL[status]}
    </span>
  );
}

const cell = (v: unknown, cls = "") => (
  <span className={`text-xs whitespace-nowrap ${cls}`}>
    {v === undefined || v === null || v === "" || v === 0 ? "-" : String(v)}
  </span>
);

// ------------------------------------------------------------
// Dashboard angka (dari insight)
// ------------------------------------------------------------

// Batang distribusi C / P / NC (warna + teks, bukan warna saja)
function Distribution({ check }: { check: ManifestCheck }) {
  const parts: [ManifestCheckStatus, number][] = [
    ["C", check.clear],
    ["P", check.process],
    ["NC", check.not_clear],
  ];
  return (
    <div className="flex flex-col gap-2">
      <div
        className="flex h-4 w-full overflow-hidden rounded-full bg-slate-100"
        role="img"
        aria-label={parts
          .map(([s, n]) => `${CHECK_LABEL[s]} ${nf.format(n)}`)
          .join(", ")}
      >
        {parts.map(
          ([s, n]) =>
            n > 0 && (
              <div
                key={s}
                className="h-full"
                style={{
                  width: `${pct(n, check.total)}%`,
                  background: CHECK_TONE[s],
                }}
              />
            ),
        )}
      </div>
      <div className="flex flex-wrap justify-between gap-2 text-xs text-slate-600">
        {parts.map(([s, n]) => (
          <span key={s}>
            <b style={{ color: CHECK_TONE[s] }}>{s}</b> {CHECK_LABEL[s]}:{" "}
            {nf.format(n)} ({pf.format(pct(n, check.total))}%)
          </span>
        ))}
      </div>
    </div>
  );
}

function Card({
  label,
  value,
  hint,
  status,
}: {
  label: string;
  value: number;
  hint?: string;
  status?: ManifestCheckStatus;
}) {
  return (
    <AssetLayoutFix>
      <div className="flex flex-col gap-1">
        <span className="text-xs font-semibold text-slate-500">{label}</span>
        <span
          className="text-2xl font-bold text-slate-800"
          style={
            status && value > 0 ? { color: CHECK_TONE[status] } : undefined
          }
        >
          {nf.format(value)}
        </span>
        {hint && <span className="text-xs text-slate-500">{hint}</span>}
      </div>
    </AssetLayoutFix>
  );
}

function CheckDashboard({
  check,
  station,
  onStation,
}: {
  check: ManifestCheck;
  station: string;
  onStation: (s: string) => void;
}) {
  const t = check.total;
  return (
    <AssetPanel
      title={`${check.label} check`}
      note={`Each case = one coupon with bag weight above pieces × 32 kg. STATION comes from SIGN filled by the admin.${
        check.updated ? ` Last change ${fmtStamp(check.updated)}` : ""
      }`}
    >
      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-5">
        <Card
          label={`Total ${check.label.toLowerCase()} coupons`}
          value={t}
          hint={
            check.no_sign > 0
              ? `${nf.format(check.no_sign)} without SIGN yet`
              : undefined
          }
        />
        <Card
          label="Stations"
          value={check.stations}
          hint="From SIGN (first 3 letters)"
        />
        <Card
          label="Status C · Clear"
          value={check.clear}
          hint={`${pf.format(pct(check.clear, t))}% of all`}
          status="C"
        />
        <Card
          label="Status P · Process"
          value={check.process}
          hint={`${pf.format(pct(check.process, t))}% · waiting for admin review`}
          status="P"
        />
        <Card
          label="Status NC · Not clear"
          value={check.not_clear}
          hint={`${pf.format(pct(check.not_clear, t))}% · ${nf.format(check.aged)} older than ${check.aged_days} days`}
          status="NC"
        />
      </div>
      <div className="rounded-xl bg-slate-50 p-3 ring-1 ring-slate-200">
        <div className="mb-2 text-sm font-semibold text-slate-700">
          Status distribution
        </div>
        <Distribution check={check} />
      </div>
      <AssetDataTable
        rows={check.by_station}
        rowKey={(r) => r.key || "-"}
        onRowClick={(r) => onStation(station === r.key ? "*" : r.key)}
        selected={(r) => station === r.key}
        empty="No cases in this period."
        height="max-h-80"
        cards={false}
        columns={[
          {
            key: "key",
            title: "Station",
            render: (r) => (
              <span className="text-xs font-semibold">
                {r.key || "No SIGN yet"}
              </span>
            ),
          },
          {
            key: "total",
            title: "Coupons",
            align: "right",
            render: (r) => cell(nf.format(r.total)),
          },
          ...(["clear", "process", "not_clear"] as const).map((k) => {
            const s: ManifestCheckStatus =
              k === "clear" ? "C" : k === "process" ? "P" : "NC";
            return {
              key: k,
              title: CHECK_LABEL[s],
              align: "right" as const,
              render: (r: (typeof check.by_station)[number]) => (
                <span
                  className="text-xs font-semibold"
                  style={r[k] > 0 ? { color: CHECK_TONE[s] } : undefined}
                >
                  {nf.format(r[k])}
                </span>
              ),
            };
          }),
          {
            key: "aged",
            title: `NC > ${check.aged_days} days`,
            align: "right",
            render: (r) => (
              <span
                className={`text-xs ${r.aged > 0 ? "font-semibold text-red-800" : ""}`}
              >
                {nf.format(r.aged)}
              </span>
            ),
          },
          {
            key: "share",
            title: "Clear share",
            render: (r) => (
              <span className="flex items-center gap-2 text-xs">
                <span className="flex h-2 w-24 overflow-hidden rounded-full bg-slate-200">
                  <span
                    className="h-full"
                    style={{
                      width: `${pct(r.clear, r.total)}%`,
                      background: STATUS_COLOR.good,
                    }}
                  />
                </span>
                {pf.format(pct(r.clear, r.total))}%
              </span>
            ),
          },
        ]}
      />
      <p className="text-xs text-slate-500">
        Click a station to show only its coupons in the list below.
      </p>
    </AssetPanel>
  );
}

// ------------------------------------------------------------
// Bagian lengkap: dashboard + daftar kupon
// ------------------------------------------------------------

export function CheckSection({
  check,
  query,
  canReview,
  canSubmit,
}: {
  check: ManifestCheck;
  query: Required<ManifestQuery>;
  canReview: boolean;
  canSubmit: boolean;
}) {
  // "*" = semua station
  const [station, stationSet] = useState("*");
  return (
    <>
      <CheckDashboard check={check} station={station} onStation={stationSet} />
      {(canReview || canSubmit) && (
        <CasesPanel
          key={`${query.tab}-${query.ds}-${query.de}-${query.al}-${query.og}`}
          query={query}
          label={check.label}
          station={station}
          onStation={stationSet}
        />
      )}
    </>
  );
}

type StatusFilter = "ALL" | ManifestCheckStatus;

function CasesPanel({
  query,
  label,
  station,
  onStation,
}: {
  query: Required<ManifestQuery>;
  label: string;
  station: string;
  onStation: (s: string) => void;
}) {
  const router = useRouter();
  const [queue, queueSet] = useState(false);
  const [tick, tickSet] = useState(0);
  const [res, resSet] = useState<{
    data?: ManifestCheckCases;
    error?: string;
  }>();
  const [loading, startLoading] = useTransition();
  const [status, statusSet] = useState<StatusFilter>("ALL");
  const [search, searchSet] = useState("");
  const [open, openSet] = useState<ManifestCheckRow | null>(null);
  const [upload, uploadSet] = useState(false);
  const { tab, ds, de, al, og } = query;

  useEffect(() => {
    startLoading(async () => {
      resSet(await ActionManifestCheckCases({ tab, ds, de, al, og }, queue));
    });
  }, [tab, ds, de, al, og, queue, tick]);

  const reload = useCallback(() => {
    tickSet((t) => t + 1);
    router.refresh();
  }, [router]);

  const d = res?.data;
  const review = !!d?.can_review;
  const stations = useMemo(
    () => [...new Set((d?.rows ?? []).map((r) => r.station))].sort(),
    [d],
  );
  const rows = useMemo(() => {
    const q = search.trim().toUpperCase();
    return (d?.rows ?? []).filter(
      (r) =>
        (status === "ALL" || r.status === status) &&
        (station === "*" || r.station === station) &&
        (!q ||
          [
            r.pnr,
            r.ticket,
            r.first_name,
            r.last_name,
            r.sign,
            r.bagtag,
            r.staff,
          ]
            .join(" ")
            .toUpperCase()
            .includes(q)),
    );
  }, [d, status, station, search]);
  // Kupon lain di flight yang sama (untuk satu jawaban sekaligus)
  const sameFlight = (r: ManifestCheckRow) =>
    (d?.rows ?? []).filter((x) => x.key === r.key);

  const queueLabel = review
    ? "Waiting for review (P), all dates"
    : "To answer (NC), all dates";

  return (
    <>
      <AssetPanel
        title={`${label} coupons`}
        note={
          loading
            ? "Loading coupons…"
            : (res?.error ??
              (queue
                ? `${queueLabel}. ${nf.format(d?.total ?? 0)} coupons`
                : `${nf.format(d?.total ?? 0)} coupons in ${ymd(d?.from)} – ${ymd(d?.to)}${
                    review
                      ? ". Click a coupon to fill the admin columns or decide Clear / Not clear"
                      : ". Click a coupon to send the settlement and supporting files"
                  }`) +
                ((d?.total ?? 0) > (d?.limit ?? Infinity)
                  ? `. Showing the first ${nf.format(d!.limit)}`
                  : ""))
        }
        action={
          review && (
            <div className="flex flex-wrap items-center justify-center gap-2">
              <AssetDownload
                target="flight-manifest-check"
                className="h-8 w-20"
                disabled={!d || d.total === 0}
                params={{
                  tab,
                  date_start: ds,
                  date_end: de,
                  airline: al,
                  departure: og,
                  queue: queue ? "1" : "",
                }}
              />
              <button
                type="button"
                className={BTN_DARK}
                onClick={() => uploadSet((v) => !v)}
                aria-expanded={upload}
              >
                <FileUp className="h-4 w-4" /> Upload CSV
              </button>
            </div>
          )
        }
      >
        <div className="flex flex-wrap items-end gap-2">
          <div
            className="flex w-fit gap-0.5 rounded-lg bg-white p-0.5 ring-1 ring-slate-200"
            role="radiogroup"
            aria-label="Status"
          >
            {(["ALL", "NC", "P", "C"] as const).map((s) => {
              const n =
                s === "ALL"
                  ? (d?.total ?? 0)
                  : s === "C"
                    ? (d?.counts.clear ?? 0)
                    : s === "P"
                      ? (d?.counts.process ?? 0)
                      : (d?.counts.not_clear ?? 0);
              return (
                <button
                  key={s}
                  type="button"
                  role="radio"
                  aria-checked={status === s}
                  onClick={() => statusSet(s)}
                  className={`cursor-pointer rounded-md px-2.5 py-1.5 text-xs font-semibold whitespace-nowrap duration-200 ${
                    status === s
                      ? "bg-sky-800 text-white"
                      : "text-slate-600 hover:bg-slate-100"
                  }`}
                >
                  {s === "ALL" ? "All" : `${s} · ${CHECK_LABEL[s]}`} (
                  {nf.format(n)})
                </button>
              );
            })}
          </div>
          <label className={LABEL}>
            Station
            <select
              className={`${INPUT} w-36 cursor-pointer`}
              value={station}
              onChange={(e) => onStation(e.target.value)}
            >
              <option value="*">All stations</option>
              {stations.map((s) => (
                <option key={s || "-"} value={s}>
                  {s || "No SIGN yet"}
                </option>
              ))}
            </select>
          </label>
          <label className={LABEL}>
            Search
            <span className="flex h-8 w-56 items-center gap-2 rounded-lg bg-white px-2.5 ring-1 ring-slate-200 focus-within:ring-2 focus-within:ring-sky-600">
              <Search className="h-4 w-4 text-slate-400" aria-hidden="true" />
              <input
                className="w-full min-w-0 bg-transparent text-sm outline-none"
                placeholder="PNR, VCR, name, SIGN"
                value={search}
                onChange={(e) => searchSet(e.target.value)}
              />
            </span>
          </label>
          <label className="flex h-8 cursor-pointer items-center gap-2 rounded-lg bg-white px-2.5 text-xs font-semibold text-slate-700 ring-1 ring-slate-200">
            <input
              type="checkbox"
              className="h-4 w-4 cursor-pointer accent-sky-800"
              checked={queue}
              onChange={(e) => queueSet(e.target.checked)}
            />
            {queueLabel}
          </label>
        </div>

        <div className="relative min-h-40">
          <AssetLoadingMini show={loading} size="sm" />
          <AssetDataTable
            rows={rows}
            rowKey={(r) => `${r.key}-${r.cpn}`}
            onRowClick={(r) => openSet(r)}
            selected={(r) => open?.key === r.key && open?.cpn === r.cpn}
            empty={
              res?.error ??
              (queue
                ? "Nothing in the queue."
                : review
                  ? `No ${label.toLowerCase()} coupons in this period.`
                  : `No ${label.toLowerCase()} coupons for your station in this period. Coupons appear after the admin fills SIGN.`)
            }
            height="max-h-120"
            first={{
              title: "STATUS",
              render: (r) => <CheckBadge status={r.status} />,
            }}
            action={{ label: "Open", onClick: (r) => openSet(r) }}
            card={{
              title: (r) => `${r.airline}${r.flight} ${ymd(r.date)} · ${r.pnr}`,
              meta: (r) => `${r.first_name} ${r.last_name}`,
              badge: (r) => <CheckBadge status={r.status} />,
              columns: ["station", "ticket", "weight", "sign", "settlement"],
            }}
            columns={sheetColumns}
          />
        </div>
      </AssetPanel>
      {review && upload && (
        <UploadPanel
          tab={tab}
          onClose={() => uploadSet(false)}
          onSaved={reload}
        />
      )}
      {open && (
        <CaseDialog
          key={`${open.key}-${open.cpn}`}
          row={open}
          sameFlight={sameFlight(open)}
          query={query}
          onClose={() => openSet(null)}
          onSaved={() => {
            reload();
          }}
        />
      )}
    </>
  );
}

// Kolom tabel = kolom sheet surcharge (STATUS di kolom pertama sticky)
const sheetColumns: {
  key: string;
  title: string;
  align?: "right";
  render: (r: ManifestCheckRow) => React.ReactNode;
}[] = [
  {
    key: "station",
    title: "STATION",
    render: (r) => cell(r.station, "font-semibold"),
  },
  { key: "month", title: "MONTH", render: (r) => cell(fmtMonth(r.month)) },
  { key: "airline", title: "AL", render: (r) => cell(r.airline) },
  { key: "flight", title: "FNO", render: (r) => cell(r.flight) },
  { key: "date", title: "DOT", render: (r) => cell(ymd(r.date)) },
  { key: "depart", title: "DEP", render: (r) => cell(r.depart) },
  { key: "arrive", title: "ARR", render: (r) => cell(r.arrive) },
  { key: "first_name", title: "FIRST NAME", render: (r) => cell(r.first_name) },
  { key: "last_name", title: "LAST NAME", render: (r) => cell(r.last_name) },
  { key: "group", title: "GROUP", render: (r) => cell(r.group) },
  {
    key: "total_pax",
    title: "TTL PAX",
    align: "right",
    render: (r) => cell(r.total_pax),
  },
  { key: "seat", title: "SEAT", render: (r) => cell(r.seat) },
  { key: "ticket", title: "VCR", render: (r) => cell(r.ticket) },
  { key: "coupon", title: "CPN", render: (r) => cell(fmtCoupon(r.coupon)) },
  { key: "class", title: "CLS", render: (r) => cell(r.class) },
  {
    key: "pieces",
    title: "PCS",
    align: "right",
    render: (r) => cell(r.pieces, "font-semibold text-red-700"),
  },
  {
    key: "weight",
    title: "WEIGHT",
    align: "right",
    render: (r) => (
      <span
        className="text-xs font-semibold whitespace-nowrap text-red-700"
        title={`Passenger: ${r.pax_weight} kg in ${r.pax_pieces} pcs (limit ${r.pax_pieces * 32} kg)`}
      >
        {r.weight || r.pax_weight}
      </span>
    ),
  },
  { key: "bagtag", title: "BAGTAG", render: (r) => cell(r.bagtag) },
  {
    key: "surcharge",
    title: "SURCHARGE BAG",
    render: (r) => (
      <span className="rounded bg-yellow-200 px-1.5 py-0.5 text-xs font-semibold whitespace-nowrap text-yellow-950">
        {r.surcharge}
      </span>
    ),
  },
  { key: "sign", title: "SIGN", render: (r) => cell(r.sign) },
  { key: "staff", title: "STAFF NAME", render: (r) => cell(r.staff) },
  {
    key: "comment",
    title: "COMMENT",
    render: (r) => (
      <span className="block max-w-56 truncate text-xs" title={r.comment}>
        {r.comment || "-"}
      </span>
    ),
  },
  {
    key: "issued",
    title: "DOI",
    render: (r) => cell(r.issued ? ymd(Math.floor(r.issued / 10000)) : ""),
  },
  { key: "pnr", title: "PNR CODE", render: (r) => cell(r.pnr) },
  {
    key: "pnr_interline",
    title: "PNR INTERLINE",
    render: (r) => cell(r.pnr_interline),
  },
  {
    key: "settlement",
    title: "SETTLEMENT",
    render: (r) => (
      <span
        className="flex max-w-64 items-center gap-1 text-xs"
        title={r.settlement}
      >
        {r.files.length > 0 && (
          <span className="flex shrink-0 items-center gap-0.5 text-sky-800">
            <Paperclip className="h-3 w-3" aria-hidden="true" />
            {r.files.length}
          </span>
        )}
        <span className="truncate">{r.settlement || "-"}</span>
      </span>
    ),
  },
  { key: "region", title: "REGION", render: (r) => cell(r.region) },
  {
    key: "sent",
    title: "SENT EMAIL",
    render: (r) => cell(r.sent ? ymd(r.sent) : ""),
  },
];

// ------------------------------------------------------------
// Dialog satu kupon
// ------------------------------------------------------------

// Foto dikecilkan di browser sebelum dikirim (file disimpan selamanya)
async function compressImage(file: File): Promise<File> {
  if (!/^image\/(jpeg|png)$/.test(file.type) || file.size < 300 * 1024)
    return file;
  try {
    const bitmap = await createImageBitmap(file);
    const scale = Math.min(1, 1600 / Math.max(bitmap.width, bitmap.height));
    const canvas = document.createElement("canvas");
    canvas.width = Math.round(bitmap.width * scale);
    canvas.height = Math.round(bitmap.height * scale);
    const g = canvas.getContext("2d");
    if (!g) return file;
    g.fillStyle = "#fff";
    g.fillRect(0, 0, canvas.width, canvas.height);
    g.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
    const blob = await new Promise<Blob | null>((ok) =>
      canvas.toBlob(ok, "image/jpeg", 0.8),
    );
    if (!blob || blob.size >= file.size) return file;
    return new File([blob], file.name.replace(/\.(png|jpe?g)$/i, "") + ".jpg", {
      type: "image/jpeg",
    });
  } catch {
    return file;
  }
}

type AdminDraft = {
  bagtag: string;
  sign: string;
  staff: string;
  comment: string;
  region: string;
  sent: string;
  note: string;
  status: "" | "C" | "NC";
};

const draftOf = (r: ManifestCheckRow): AdminDraft => ({
  bagtag: r.bagtag,
  sign: r.sign,
  staff: r.staff,
  comment: r.comment,
  region: r.region,
  sent: ymdIso(r.sent),
  note: r.note,
  status: "",
});

function Fact({
  k,
  v,
  strong,
}: {
  k: string;
  v: React.ReactNode;
  strong?: boolean;
}) {
  return (
    <div className="flex flex-col">
      <dt className="text-[0.625rem] font-semibold tracking-wide text-slate-500 uppercase">
        {k}
      </dt>
      <dd
        className={`text-sm ${strong ? "font-semibold text-red-700" : "text-slate-800"}`}
      >
        {v === "" || v === undefined || v === null ? "-" : v}
      </dd>
    </div>
  );
}

function CaseDialog({
  row,
  sameFlight,
  query,
  onClose,
  onSaved,
}: {
  row: ManifestCheckRow;
  sameFlight: ManifestCheckRow[];
  query: Required<ManifestQuery>;
  onClose: () => void;
  onSaved: () => void;
}) {
  const [r, rSet] = useState(row);
  const [history, historySet] = useState<ManifestCheckHistory[]>([]);
  const [draft, draftSet] = useState<AdminDraft>(() => draftOf(row));
  const [settle, settleSet] = useState(row.settlement);
  const [files, filesSet] = useState<File[]>([]);
  const [also, alsoSet] = useState<Set<string>>(new Set());
  const [msg, msgSet] = useState<{ ok?: string; error?: string }>();
  const [busy, start] = useTransition();
  const box = useRef<HTMLDivElement>(null);
  const { tab, ds, de, al, og } = query;

  const load = useCallback(() => {
    start(async () => {
      const out = await ActionManifestCheckCase(
        { tab, ds, de, al, og },
        row.key,
        row.cpn,
      );
      if (out.data) {
        rSet(out.data.case);
        historySet(out.data.history);
        draftSet(draftOf(out.data.case));
        settleSet(out.data.case.settlement);
      } else msgSet({ error: out.error });
    });
  }, [tab, ds, de, al, og, row.key, row.cpn]);
  useEffect(load, [load]);

  const base = draftOf(r);
  const dirty =
    (Object.keys(base) as (keyof AdminDraft)[]).some(
      (k) => draft[k] !== base[k],
    ) ||
    (r.can_submit && (settle !== r.settlement || files.length > 0));
  const close = () => {
    if (dirty && !window.confirm("Changes are not saved yet. Close anyway?"))
      return;
    onClose();
  };
  useEffect(() => box.current?.focus(), []);
  useEffect(() => {
    const esc = (e: KeyboardEvent) => e.key === "Escape" && close();
    window.addEventListener("keydown", esc);
    return () => window.removeEventListener("keydown", esc);
  });

  const saveAdmin = () => {
    const item: ManifestCheckEdit = { key: r.key, cpn: r.cpn };
    (
      ["bagtag", "sign", "staff", "comment", "region", "sent", "note"] as const
    ).forEach((k) => {
      if (draft[k] !== base[k]) item[k] = draft[k];
    });
    if (draft.status) item.status = draft.status;
    msgSet(undefined);
    start(async () => {
      const out = await ActionManifestCheckSave(query, [item]);
      if (out.error) return msgSet({ error: out.error });
      msgSet({ ok: "Saved" });
      onSaved();
      load();
    });
  };

  const pickFiles = async (list: FileList | null) => {
    if (!list) return;
    msgSet(undefined);
    const out: File[] = [];
    for (const f of Array.from(list)) {
      const small = await compressImage(f);
      if (small.size > FILE_MAX) {
        msgSet({
          error: `${f.name} is ${fmtSize(small.size)}. Compress it below 2 MB first`,
        });
        continue;
      }
      out.push(small);
    }
    filesSet((cur) => [...cur, ...out].slice(0, 5));
  };

  const submit = () => {
    const form = new FormData();
    form.set("key", r.key);
    form.set("settlement", settle);
    form.append("cpn", r.cpn);
    also.forEach((c) => form.append("cpn", c));
    files.forEach((f) => form.append("file", f, f.name));
    msgSet(undefined);
    start(async () => {
      const out = await ActionManifestCheckSubmit(query, form);
      if (out.error) return msgSet({ error: out.error });
      msgSet({
        ok: `Sent for review (${nf.format(out.changed ?? 0)} coupons)`,
      });
      filesSet([]);
      alsoSet(new Set());
      onSaved();
      load();
    });
  };

  const removeFile = (id: string, name: string) => {
    if (!window.confirm(`Remove ${name} from this coupon?`)) return;
    start(async () => {
      const out = await ActionManifestCheckFileDelete(query, r.key, r.cpn, id);
      if (out.error) return msgSet({ error: out.error });
      onSaved();
      load();
    });
  };

  const others = sameFlight.filter((x) => x.cpn !== r.cpn && x.can_submit);
  const set = (k: keyof AdminDraft) => (v: string) =>
    draftSet((d) => ({ ...d, [k]: v }));
  const signStation = /^[A-Z]{3}/.test(
    draft.sign.toUpperCase().replace(/\s/g, ""),
  )
    ? draft.sign.toUpperCase().replace(/\s/g, "").slice(0, 3)
    : "";
  const needReason =
    r.status === "P" && draft.status === "NC" && !draft.note.trim();

  return (
    <AssetPortal>
      <div
        className="fixed inset-0 z-60 flex items-start justify-center overflow-y-auto bg-slate-900/40 p-3"
        role="dialog"
        aria-modal="true"
        aria-label={`Coupon ${r.ticket || r.cpn}`}
        onMouseDown={(e) => e.target === e.currentTarget && close()}
      >
        <div
          ref={box}
          tabIndex={-1}
          className="relative my-6 flex w-full max-w-4xl flex-col gap-3 rounded-xl bg-slate-100 p-4 ring ring-white outline-none"
        >
          <AssetLoadingMini show={busy} size="sm" />
          <div className="flex flex-wrap items-start justify-between gap-2">
            <div className="flex flex-col gap-1">
              <div className="flex flex-wrap items-center gap-2">
                <span className="text-lg font-semibold text-slate-800">
                  {r.airline}
                  {r.flight} {r.depart}-{r.arrive} · {ymd(r.date)}
                </span>
                <CheckBadge status={r.status} />
              </div>
              <span className="text-sm text-slate-600">
                {r.first_name} {r.last_name} · PNR {r.pnr} · VCR{" "}
                {r.ticket || "-"} {fmtCoupon(r.coupon)}
              </span>
            </div>
            <button type="button" onClick={close} className={BTN_LIGHT}>
              <X className="h-3.5 w-3.5" /> Close
            </button>
          </div>

          {/* Data dari manifest */}
          <dl className="grid grid-cols-2 gap-x-4 gap-y-2 rounded-xl bg-white p-3 ring-1 ring-slate-200 sm:grid-cols-4 lg:grid-cols-6">
            <Fact k="Month" v={fmtMonth(r.month)} />
            <Fact k="Group" v={r.group} />
            <Fact k="Ttl pax" v={r.total_pax || ""} />
            <Fact k="Seat" v={r.seat} />
            <Fact k="Class" v={r.class} />
            <Fact
              k="DOI"
              v={r.issued ? ymd(Math.floor(r.issued / 10000)) : ""}
            />
            <Fact k="PCS (total)" v={r.pieces || ""} strong />
            <Fact
              k="Weight (total)"
              v={r.weight ? `${r.weight} kg` : ""}
              strong
            />
            <Fact
              k="Passenger bags"
              v={`${r.pax_weight} kg / ${r.pax_pieces} pcs`}
              strong
            />
            <Fact k="Limit" v={`${r.pax_pieces * 32} kg`} />
            <Fact k="PNR interline" v={r.pnr_interline} />
            <Fact k="Surcharge bag" v={r.surcharge} />
          </dl>

          {msg?.error && (
            <p
              role="alert"
              className="rounded-lg bg-red-50 p-2 text-sm text-red-800 ring-1 ring-red-200"
            >
              {msg.error}
            </p>
          )}
          {msg?.ok && (
            <p
              role="status"
              className="rounded-lg bg-green-50 p-2 text-sm text-green-900 ring-1 ring-green-200"
            >
              {msg.ok}
            </p>
          )}

          {/* Kolom admin */}
          <section className="flex flex-col gap-3 rounded-xl bg-white p-3 ring-1 ring-slate-200">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <h3 className="text-sm font-semibold text-slate-700">Admin</h3>
              <span className="text-xs text-slate-500">
                Station:{" "}
                <b className="text-slate-700">
                  {r.station || "not set (fill SIGN)"}
                </b>
                {r.updated_by &&
                  ` · last change by ${r.updated_by} ${fmtStamp(r.updated_at)}`}
              </span>
            </div>
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
              <label className={LABEL}>
                BAGTAG
                <input
                  className={INPUT}
                  value={draft.bagtag}
                  maxLength={60}
                  disabled={!r.can_edit}
                  onChange={(e) => set("bagtag")(e.target.value)}
                />
              </label>
              <label className={LABEL}>
                <span>
                  SIGN{" "}
                  {signStation && (
                    <span className="font-normal text-slate-500">
                      → station {signStation}
                    </span>
                  )}
                </span>
                <input
                  className={`${INPUT} uppercase`}
                  value={draft.sign}
                  maxLength={12}
                  placeholder="e.g. PENP8E"
                  disabled={!r.can_edit}
                  onChange={(e) => set("sign")(e.target.value)}
                />
              </label>
              <label className={LABEL}>
                STAFF NAME
                <input
                  className={INPUT}
                  value={draft.staff}
                  maxLength={60}
                  disabled={!r.can_edit}
                  onChange={(e) => set("staff")(e.target.value)}
                />
              </label>
              <label className={`${LABEL} sm:col-span-2 lg:col-span-3`}>
                COMMENT
                <input
                  className={INPUT}
                  value={draft.comment}
                  maxLength={300}
                  placeholder="e.g. SURCHARGE BAGGAGE"
                  disabled={!r.can_edit}
                  onChange={(e) => set("comment")(e.target.value)}
                />
              </label>
              <label className={LABEL}>
                REGION
                <input
                  className={`${INPUT} uppercase`}
                  value={draft.region}
                  maxLength={60}
                  placeholder="e.g. INDONESIA"
                  disabled={!r.can_edit}
                  onChange={(e) => set("region")(e.target.value)}
                />
              </label>
              <label className={LABEL}>
                SENT EMAIL
                <input
                  type="date"
                  className={`${INPUT} cursor-pointer`}
                  onClick={(e) => openDatePicker(e.currentTarget)}
                  value={draft.sent}
                  disabled={!r.can_edit}
                  onChange={(e) => set("sent")(e.target.value)}
                />
              </label>
            </div>
            {r.can_edit ? (
              <div className="flex flex-col gap-2 border-t border-slate-200 pt-3">
                <div className="flex flex-wrap items-end gap-2">
                  <div className="flex flex-col gap-1">
                    <span className="text-xs font-semibold text-slate-600">
                      Decision
                    </span>
                    <div
                      className="flex w-fit gap-0.5 rounded-lg bg-slate-100 p-0.5"
                      role="radiogroup"
                      aria-label="Decision"
                    >
                      {(
                        [
                          ["", `Keep ${r.status}`],
                          ["C", "C · Clear"],
                          ["NC", "NC · Not clear"],
                        ] as const
                      ).map(([s, text]) => (
                        <button
                          key={s || "keep"}
                          type="button"
                          role="radio"
                          aria-checked={draft.status === s}
                          onClick={() => draftSet((d) => ({ ...d, status: s }))}
                          className={`cursor-pointer rounded-md px-2.5 py-1.5 text-xs font-semibold whitespace-nowrap duration-150 ${
                            draft.status === s
                              ? s === "C"
                                ? "bg-green-700 text-white"
                                : s === "NC"
                                  ? "bg-red-700 text-white"
                                  : "bg-sky-800 text-white"
                              : "text-slate-600 hover:bg-white"
                          }`}
                        >
                          {text}
                        </button>
                      ))}
                    </div>
                  </div>
                  <label className={`${LABEL} min-w-60 grow`}>
                    Note{" "}
                    {r.status === "P" && draft.status === "NC" && (
                      <span className="text-red-700">(reason required)</span>
                    )}
                    <input
                      className={INPUT}
                      value={draft.note}
                      maxLength={300}
                      placeholder="Reason for the station when returning to Not clear"
                      onChange={(e) => set("note")(e.target.value)}
                    />
                  </label>
                  <button
                    type="button"
                    className={BTN_DARK}
                    disabled={
                      busy ||
                      needReason ||
                      !(Object.keys(base) as (keyof AdminDraft)[]).some(
                        (k) => draft[k] !== base[k],
                      )
                    }
                    onClick={saveAdmin}
                  >
                    <Save className="h-4 w-4" /> Save
                  </button>
                </div>
              </div>
            ) : (
              r.note && (
                <p className="rounded-lg bg-amber-50 p-2 text-sm text-amber-900 ring-1 ring-amber-200">
                  Admin note: {r.note}
                </p>
              )
            )}
          </section>

          {/* Settlement station */}
          <section className="flex flex-col gap-3 rounded-xl bg-white p-3 ring-1 ring-slate-200">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <h3 className="text-sm font-semibold text-slate-700">
                Settlement (station)
              </h3>
              {r.submitted_by && (
                <span className="text-xs text-slate-500">
                  Sent by {r.submitted_by} {fmtStamp(r.submitted_at)}
                </span>
              )}
            </div>
            {r.can_submit ? (
              <label className={LABEL}>
                SETTLEMENT
                <textarea
                  className={`${INPUT} h-20 py-2`}
                  value={settle}
                  maxLength={300}
                  placeholder="What happened and how it was settled, e.g. APPROVED BY CM (ACTUAL WEIGHT 25 KG)"
                  onChange={(e) => settleSet(e.target.value)}
                />
              </label>
            ) : (
              <p className="text-sm text-slate-800">{r.settlement || "-"}</p>
            )}

            <div className="flex flex-col gap-1.5">
              <span className="text-xs font-semibold text-slate-600">
                Supporting files ({r.files.length})
              </span>
              {r.files.length === 0 && (
                <span className="text-xs text-slate-500">No files yet.</span>
              )}
              <ul className="flex flex-col gap-1">
                {r.files.map((f) => (
                  <li
                    key={f.id}
                    className="flex items-center gap-2 rounded-lg bg-slate-50 px-2 py-1.5 text-xs ring-1 ring-slate-200"
                  >
                    {f.type === "msg" || f.type === "eml" ? (
                      <Mail
                        className="h-4 w-4 shrink-0 text-slate-500"
                        aria-hidden="true"
                      />
                    ) : (
                      <FileText
                        className="h-4 w-4 shrink-0 text-slate-500"
                        aria-hidden="true"
                      />
                    )}
                    <a
                      href={fileUrl(f.id)}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="truncate font-semibold text-sky-800 hover:underline"
                    >
                      {f.name}
                    </a>
                    <span className="shrink-0 text-slate-500">
                      {fmtSize(f.size)} · {f.by} {fmtStamp(f.at)}
                      {f.type === "msg" ? " · download" : ""}
                    </span>
                    <span className="grow" />
                    {(r.can_edit || r.can_submit) && (
                      <button
                        type="button"
                        onClick={() => removeFile(f.id, f.name)}
                        aria-label={`Remove ${f.name}`}
                        className="cursor-pointer rounded p-1 text-slate-500 hover:bg-red-50 hover:text-red-700"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    )}
                  </li>
                ))}
              </ul>
            </div>

            {r.can_submit && (
              <div className="flex flex-col gap-3 border-t border-slate-200 pt-3">
                <div className="flex flex-wrap items-center gap-2">
                  <input
                    type="file"
                    multiple
                    accept={FILE_ACCEPT}
                    className="sr-only"
                    id="check-files"
                    onChange={(e) => {
                      pickFiles(e.target.files);
                      e.target.value = "";
                    }}
                  />
                  <label htmlFor="check-files" className={BTN_LIGHT}>
                    <Paperclip className="h-4 w-4" /> Add files
                  </label>
                  <span className="text-xs text-slate-500">
                    JPG, PNG, PDF, TXT, MSG, EML · up to 2 MB each, 5 per send.
                    Photos are made smaller automatically.
                  </span>
                </div>
                {files.length > 0 && (
                  <ul className="flex flex-col gap-1">
                    {files.map((f, i) => (
                      <li
                        key={`${f.name}-${i}`}
                        className="flex items-center gap-2 text-xs text-slate-700"
                      >
                        <Paperclip
                          className="h-3.5 w-3.5 text-slate-400"
                          aria-hidden="true"
                        />
                        {f.name} · {fmtSize(f.size)}
                        <button
                          type="button"
                          className="cursor-pointer text-red-700 hover:underline"
                          onClick={() =>
                            filesSet((cur) => cur.filter((_, j) => j !== i))
                          }
                        >
                          remove
                        </button>
                      </li>
                    ))}
                  </ul>
                )}
                {others.length > 0 && (
                  <fieldset className="flex flex-col gap-1">
                    <legend className="mb-1 text-xs font-semibold text-slate-600">
                      Use the same answer for other coupons on this flight
                    </legend>
                    {others.map((x) => (
                      <label
                        key={x.cpn}
                        className="flex cursor-pointer items-center gap-2 text-xs text-slate-700"
                      >
                        <input
                          type="checkbox"
                          className="h-4 w-4 cursor-pointer accent-sky-800"
                          checked={also.has(x.cpn)}
                          onChange={() =>
                            alsoSet((s) => {
                              const out = new Set(s);
                              if (out.has(x.cpn)) out.delete(x.cpn);
                              else out.add(x.cpn);
                              return out;
                            })
                          }
                        />
                        {x.first_name} {x.last_name} · PNR {x.pnr} · VCR{" "}
                        {x.ticket} {fmtCoupon(x.coupon)}
                        <CheckBadge status={x.status} />
                      </label>
                    ))}
                  </fieldset>
                )}
                <div className="flex justify-end">
                  <button
                    type="button"
                    className={BTN_DARK}
                    disabled={
                      busy ||
                      !settle.trim() ||
                      (files.length === 0 && r.files.length === 0)
                    }
                    title={
                      files.length === 0 && r.files.length === 0
                        ? "Attach at least one file"
                        : undefined
                    }
                    onClick={submit}
                  >
                    <Send className="h-4 w-4" /> Send for review
                    {also.size > 0 ? ` (${also.size + 1} coupons)` : ""}
                  </button>
                </div>
              </div>
            )}
            {/* Kenapa form settlement & upload file tidak tampil */}
            {!r.can_submit && r.status !== "C" && (
              <p className="rounded-lg bg-amber-50 px-2.5 py-2 text-xs text-amber-800 ring-1 ring-amber-200">
                {!r.station
                  ? "The settlement and supporting files are filled by the station after SIGN is filled (STATION = first 3 letters of SIGN)."
                  : r.can_edit
                    ? `The settlement and supporting files are sent by station ${r.station} (role with permit CHECK:SUBMIT). You review them here.`
                    : "Your role cannot send a settlement for this coupon."}
              </p>
            )}
          </section>

          {/* Riwayat */}
          <section className="flex flex-col gap-2 rounded-xl bg-white p-3 ring-1 ring-slate-200">
            <h3 className="text-sm font-semibold text-slate-700">History</h3>
            {history.length === 0 ? (
              <span className="text-xs text-slate-500">No changes yet.</span>
            ) : (
              <ol className="flex flex-col gap-1.5">
                {[...history].reverse().map((h, i) => (
                  <li
                    key={i}
                    className="flex flex-wrap items-center gap-2 text-xs text-slate-700"
                  >
                    <span className="w-36 shrink-0 text-slate-500">
                      {fmtStamp(h.updtme)}
                    </span>
                    <CheckBadge status={h.statck} />
                    <span className="font-semibold">{h.updtby}</span>
                    <span className="text-slate-500">
                      {h.actnck === "SUBMIT"
                        ? "sent settlement"
                        : h.actnck === "UPLOAD"
                          ? "CSV upload"
                          : h.actnck === "FILE"
                            ? "file"
                            : "edit"}
                    </span>
                    {h.noteck && (
                      <span className="text-slate-600">· {h.noteck}</span>
                    )}
                  </li>
                ))}
              </ol>
            )}
          </section>
        </div>
      </div>
    </AssetPortal>
  );
}

// ------------------------------------------------------------
// Upload CSV (admin)
// ------------------------------------------------------------

function UploadPanel({
  tab,
  onClose,
  onSaved,
}: {
  tab: string;
  onClose: () => void;
  onSaved: () => void;
}) {
  const [file, fileSet] = useState<File | null>(null);
  const [res, resSet] = useState<{
    data?: ManifestCheckUpload;
    error?: string;
  }>();
  const [busy, start] = useTransition();

  const send = (save: boolean) => {
    if (!file) return;
    const form = new FormData();
    form.set("file", file);
    start(async () => {
      const out = await ActionManifestCheckUpload(tab, form, save);
      resSet(out);
      if (save && out.data?.saved) onSaved();
    });
  };
  const d = res?.data;
  const saved = !!d?.saved;

  return (
    <AssetPanel
      title="Upload CSV (admin columns)"
      note="1. Download the CSV (every coupon in the current filter with its current values). 2. Fill BAGTAG, SIGN, STAFF NAME, COMMENT, REGION, SENT EMAIL, and STATUS C or NC (NOTE is required when returning P to NC). 3. Upload, check the preview, then save. An empty cell clears that column, an empty STATUS keeps it. SETTLEMENT and data columns are only for reading."
      action={
        <button type="button" onClick={onClose} className={BTN_LIGHT}>
          <X className="h-3.5 w-3.5" /> Close
        </button>
      }
    >
      <div className="relative flex flex-col gap-3">
        <AssetLoadingMini show={busy} size="sm" />
        <div className="flex flex-wrap items-center gap-2">
          <input
            type="file"
            accept=".csv,text/csv"
            className="sr-only"
            id="check-upload"
            onChange={(e) => {
              fileSet(e.target.files?.[0] ?? null);
              resSet(undefined);
            }}
          />
          <label htmlFor="check-upload" className={BTN_LIGHT}>
            <FileUp className="h-4 w-4" />
            {file ? "Change file" : "Choose CSV file"}
          </label>
          <span className="text-xs text-slate-600">
            {file ? file.name : "No file chosen (CSV, up to 5 MB)"}
          </span>
          <button
            type="button"
            className={BTN_LIGHT}
            disabled={!file || busy}
            onClick={() => send(false)}
          >
            Preview
          </button>
          <button
            type="button"
            className={BTN_DARK}
            disabled={!file || busy || !d || saved || d.changed === 0}
            onClick={() => send(true)}
            title={!d ? "Preview the file first" : undefined}
          >
            <Save className="h-4 w-4" />
            {d && !saved ? `Save ${nf.format(d.changed)} changes` : "Save"}
          </button>
        </div>
        {res?.error && (
          <p role="alert" className="text-sm text-red-700">
            {res.error}
          </p>
        )}
        {d && (
          <div
            role="status"
            className={`rounded-xl p-3 text-sm ring-1 ${
              saved
                ? "bg-green-50 text-green-900 ring-green-200"
                : "bg-slate-50 text-slate-700 ring-slate-200"
            }`}
          >
            {saved
              ? `Saved: ${nf.format(d.changed)} coupons updated.`
              : `Preview: ${nf.format(d.changed)} coupons will change.`}{" "}
            {nf.format(d.rows)} rows in file · {nf.format(d.valid)} valid (
            {nf.format(d.clear)} C, {nf.format(d.process)} P,{" "}
            {nf.format(d.not_clear)} NC) · {nf.format(d.unchanged)} unchanged
            {d.rejected > 0 && (
              <b className="text-red-800">
                {" "}
                · {nf.format(d.rejected)} rejected (not saved)
              </b>
            )}
          </div>
        )}
        {d && d.errors.length > 0 && (
          <AssetDataTable
            rows={d.errors}
            rowKey={(r, i) => `${r.line}-${i}`}
            height="max-h-80"
            cards={false}
            columns={[
              {
                key: "line",
                title: "Line",
                align: "right",
                render: (r) => cell(r.line),
              },
              { key: "flight", title: "Flight", render: (r) => cell(r.flight) },
              { key: "cpn", title: "Coupon", render: (r) => cell(r.cpn) },
              {
                key: "reason",
                title: "Why rejected",
                render: (r) => (
                  <span className="text-xs text-red-800">{r.reason}</span>
                ),
              },
            ]}
          />
        )}
        {d && d.rejected > d.errors.length && (
          <p className="text-xs text-slate-500">
            Showing the first {d.errors.length} rejected rows.
          </p>
        )}
      </div>
    </AssetPanel>
  );
}
