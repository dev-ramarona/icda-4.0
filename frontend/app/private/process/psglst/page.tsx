import { redirect } from "next/navigation";
import { getAccessToken, verifyAccessToken } from "@/lib/session";
import { LibHasPermit, PermitProcess } from "@/lib/permit";
import {
  GetMnfsmrStatus,
  GetPsglstActlog,
  GetPsglstConfig,
  GetPsglstErrlog,
  GetPsglstStatus,
} from "../handlers/process";
import PsglstView from "../ui/psglst/view";

// /private/process/psglst?d=YYYY-MM-DD (tanggal error log yang ditampilkan)
export default async function Page(props: {
  searchParams: Promise<{ d?: string }>;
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

  // Tanggal default = kemarin (proses harian H-1)
  const iso = /^\d{4}-\d{2}-\d{2}$/.test(query.d ?? "")
    ? query.d!
    : yesterdayIso();
  const datefl = Number(iso.slice(2).replaceAll("-", ""));

  const [config, status, errlog, actlog, summary] = await Promise.all([
    GetPsglstConfig(),
    GetPsglstStatus(),
    GetPsglstErrlog(datefl),
    GetPsglstActlog(),
    GetMnfsmrStatus(),
  ]);
  const error =
    config.error ||
    status.error ||
    errlog.error ||
    actlog.error ||
    summary.error;

  return (
    <PsglstView
      canRun={canRun}
      date={iso}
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
