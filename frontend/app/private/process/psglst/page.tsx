import { redirect } from "next/navigation";
import { getAccessToken, verifyAccessToken } from "@/lib/session";
import { LibHasPermit, PermitMaster, PermitProcess } from "@/lib/permit";
import {
  GetMnfsmrStatus,
  GetPsglstActlog,
  GetPsglstConfig,
  GetPsglstErrlog,
  GetPsglstStatus,
} from "../handlers/process";
import PsglstView from "../ui/psglst/view";

// /private/process/psglst?d=YYYY-MM-DD|all&ep=<jenis error>&dv=<MNFEST|SLSRPT>
// (filter Pending errors; dari ringkasan error di halaman Flight)
export default async function Page(props: {
  searchParams: Promise<{ d?: string; ep?: string; dv?: string }>;
}) {
  const [accessToken, query] = await Promise.all([
    getAccessToken(),
    props.searchParams,
  ]);
  const token = await verifyAccessToken(accessToken);
  const canRun = LibHasPermit(token.permitkey, PermitProcess.psglstRun);
  const canView =
    canRun || LibHasPermit(token.permitkey, PermitProcess.psglstView);
  if (!canView) redirect("/private");

  // Tanggal default = kemarin (proses harian H-1); "all" = semua tanggal
  const allDates = query.d === "all";
  const iso = /^\d{4}-\d{2}-\d{2}$/.test(query.d ?? "")
    ? query.d!
    : yesterdayIso();
  const datefl = Number(iso.slice(2).replaceAll("-", ""));
  const erpart = /^[a-z]{2,10}$/.test(query.ep ?? "") ? query.ep! : "";
  const division =
    query.dv === "MNFEST" || query.dv === "SLSRPT" ? query.dv : "";

  const [config, status, errlog, actlog, summary] = await Promise.all([
    GetPsglstConfig(),
    GetPsglstStatus(),
    GetPsglstErrlog({
      datefl: allDates ? undefined : datefl,
      erpart,
      erdvsn: division,
    }),
    GetPsglstActlog(),
    GetMnfsmrStatus(),
  ]);
  const error =
    config.error ||
    status.error ||
    errlog.error ||
    actlog.error ||
    summary.error;

  // Tabel master yang boleh diisi / diubah user (tombol Master di Pending errors)
  const masterSubs = ["REGION", "BLOCKTIME", "FLIGHTHOUR"].filter((sub) =>
    LibHasPermit(
      token.permitkey,
      PermitMaster.create(sub),
      PermitMaster.update(sub),
    ),
  );

  return (
    <PsglstView
      canRun={canRun}
      masterSubs={masterSubs}
      date={iso}
      allDates={allDates}
      erpart={erpart}
      division={division}
      parts={errlog.data?.parts ?? []}
      divisions={errlog.data?.divisions ?? null}
      config={
        config.data ?? { airlines: [], maxsession: 1, maxdays: 4, ready: false }
      }
      status={status.data}
      errlog={errlog.data?.data ?? []}
      errlogTotal={errlog.data?.total ?? 0}
      actlog={actlog.data?.data ?? []}
      summary={summary.data}
      error={error ?? ""}
    />
  );
}

function yesterdayIso() {
  const d = new Date(Date.now() - 24 * 3600 * 1000);
  const p = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`;
}
