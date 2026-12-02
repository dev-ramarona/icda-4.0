import AssetHeader from "@/assets/header";
import { getAccessToken, verifyAccessToken } from "@/lib/session";
import { queryFlightType } from "./models/model";
import FetchAgregate from "./ui/agregate/fetch";
import FetchInsight from "./ui/insight/fetch";
import FetchDetail from "./ui/detail/fetch";
import { ListInitial } from "./handlers/flight";
import { LibFormatNumberToDate } from "@/lib/format";
import { LibHasPermit, PermitCargo, PermitFlight } from "@/lib/permit";
import FlightTabs from "./ui/tabs";

export default async function Page(props: {
  searchParams: Promise<queryFlightType>;
}) {
  const [initialData, accessToken, querys] = await Promise.all([
    ListInitial(),
    getAccessToken(),
    props.searchParams,
  ]);
  const verifyToken = await verifyAccessToken(accessToken);
  const nowDate = initialData.dates[initialData.dates.length - 1];
  querys.insight_dot =
    querys.insight_dot || (nowDate ? LibFormatNumberToDate(nowDate) : "");
  querys.trend_metric = querys.trend_metric ?? "rph";
  querys.topbot_rank = querys.topbot_rank ?? "bottom";
  querys.topbot_period = querys.topbot_period ?? "daily";
  querys.topbot_value = querys.topbot_value ?? "score";
  querys.tbucket_period = querys.tbucket_period ?? "daily";
  querys.tbucket_value = querys.tbucket_value ?? "lf";

  // true = tidak punya izin (komponen tidak dirender)
  const noInsight = !LibHasPermit(verifyToken.permitkey, PermitFlight.insight);
  const noAgregate = !LibHasPermit(
    verifyToken.permitkey,
    PermitFlight.aggregates,
  );
  const noDetail = !LibHasPermit(
    verifyToken.permitkey,
    PermitFlight.revenueDetail,
    PermitFlight.manifestDetail,
  );

  // Download CSV per modul; detail dicek lagi per sub format (REVENUE/MANIFEST)
  const can = (...keys: string[]) =>
    LibHasPermit(verifyToken.permitkey, ...keys);
  const detailDownload = [
    can(PermitFlight.revenueDetailDownload) ? "REVENUE" : "",
    can(PermitFlight.manifestDetailDownload) ? "MANIFEST" : "",
  ].filter(Boolean);

  return (
    <main className="min-h-fit">
      <AssetHeader
        title="Flight performance"
        desc="Profitability, load factor and route performance"
      />
      {can(PermitCargo.insight, PermitCargo.aggregates) && (
        <FlightTabs active="passenger" />
      )}
      {noInsight && noAgregate && noDetail && (
        <div className="p-10 text-center text-sm text-slate-500">
          Anda belum punya akses ke data flight. Hubungi admin untuk meminta
          akses.
        </div>
      )}
      {!noInsight && initialData.dates.length === 0 && (
        <div className="p-10 text-center text-sm text-slate-500">
          Belum ada data flight yang bisa ditampilkan.
        </div>
      )}
      {initialData.dates.length > 0 && (
        <FetchInsight
          querys={querys}
          verifyPermit={noInsight}
          initialData={initialData}
          canDownload={can(PermitFlight.aggregatesDownload)}
        />
      )}
      <FetchAgregate
        querys={querys}
        verifyPermit={noAgregate}
        canDownload={can(PermitFlight.aggregatesDownload)}
      />
      <FetchDetail
        querys={querys}
        verifyPermit={noDetail}
        downloadSubs={detailDownload}
      />
      {/* Belum selesai, disembunyikan dari management sampai siap:
          <FetchInfo verifyPermit={noInsight} /> */}
    </main>
  );
}
