import AssetHeader from "@/assets/header";
import { getAccessToken, verifyAccessToken } from "@/lib/session";
import { LibHasPermit, PermitCargo, PermitFlight } from "@/lib/permit";
import { LibFormatNumberToDate } from "@/lib/format";
import FlightTabs from "../ui/tabs";
import { CargoAgregates, CargoInitial, CargoInsight } from "./handlers";
import { queryCargoType } from "./model";
import CargoInsightView from "./ui/insight";
import CargoAgregate from "./ui/agregate";

// Flight Data > Cargo: chargeable weight & revenue IDR per penerbangan
export default async function Page(props: {
  searchParams: Promise<queryCargoType>;
}) {
  const [accessToken, querys] = await Promise.all([
    getAccessToken(),
    props.searchParams,
  ]);
  const verifyToken = await verifyAccessToken(accessToken);
  const can = (...keys: string[]) =>
    LibHasPermit(verifyToken.permitkey, ...keys);
  const canInsight = can(PermitCargo.insight);
  const canAgregate = can(PermitCargo.aggregates);
  const canPassenger = can(
    PermitFlight.insight,
    PermitFlight.aggregates,
    PermitFlight.revenueDetail,
    PermitFlight.manifestDetail,
  );

  const initial =
    canInsight || canAgregate
      ? await CargoInitial()
      : { airlines: [], regions: [], dates: [] };
  const lastDate = initial.dates[initial.dates.length - 1];
  querys.insight_dot =
    querys.insight_dot || (lastDate ? LibFormatNumberToDate(lastDate) : "");

  // Insight & tabel diambil paralel
  const [insight, agregates] = await Promise.all([
    canInsight && initial.dates.length ? CargoInsight(querys, initial) : null,
    canAgregate ? CargoAgregates(querys) : null,
  ]);

  return (
    <main className="min-h-fit">
      <AssetHeader
        title="Cargo performance"
        desc="Chargeable weight and cargo revenue per flight"
      />
      {canPassenger && <FlightTabs active="cargo" />}
      {!canInsight && !canAgregate && (
        <div className="p-10 text-center text-sm text-slate-500">
          Anda belum punya akses ke data kargo. Hubungi admin untuk meminta
          akses.
        </div>
      )}
      {(canInsight || canAgregate) && initial.dates.length === 0 && (
        <div className="p-10 text-center text-sm text-slate-500">
          Belum ada data kargo yang bisa ditampilkan.
        </div>
      )}
      {insight && (
        <CargoInsightView querys={querys} initial={initial} data={insight} />
      )}
      {agregates && (
        <CargoAgregate
          querys={querys}
          rows={agregates.data}
          total={agregates.total}
          canDownload={can(PermitCargo.aggregatesDownload)}
        />
      )}
    </main>
  );
}
