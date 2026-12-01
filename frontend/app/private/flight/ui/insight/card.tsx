import { AssetInput } from "@/assets/input";
import { AssetLayoutFix } from "@/assets/layout";
import AssetKpi from "@/assets/kpi";
import {
  BadgeDollarSign,
  CalendarDaysIcon,
  Gauge,
  PlaneTakeoff,
  Scale,
  UsersRound,
  Wallet,
} from "lucide-react";
import {
  initialsType,
  InsightTypeKpi,
  InsightTypeTrend,
  queryFlightType,
} from "../../models/model";
import { LibFormatNumberToDate } from "@/lib/format";
import {
  fmtInt,
  fmtPercent,
  fmtRupiah,
  fmtYymmdd,
  KPI_TARGET,
  statusBreakEven,
  statusByTarget,
  statusProfit,
} from "@/lib/kpi";

export default function CardInsight({
  querys,
  initialData,
  dataInsight,
  trend,
  totalDataPrv,
}: {
  querys: queryFlightType;
  initialData: initialsType;
  dataInsight: InsightTypeKpi;
  trend: InsightTypeTrend[];
  totalDataPrv: number;
}) {
  const kpi = dataInsight;
  const baseline = `${totalDataPrv}-day avg`;
  const spark = (key: keyof InsightTypeTrend) =>
    trend.map((t) => Number(t[key]));
  const margin = kpi.rph > 0 ? ((kpi.rph - kpi.cph) / kpi.rph) * 100 : 0;
  const dataDate = kpi.date ? fmtYymmdd(kpi.date) : "";
  const requested = querys.insight_dot;
  const staleData =
    kpi.date > 0 && requested && LibFormatNumberToDate(kpi.date) !== requested;

  return (
    <div className="flex flex-col gap-3">
      {/* Date + profitability headline */}
      <div className="grid grid-cols-1 gap-3 md:grid-cols-3">
        <AssetLayoutFix>
          <div className="flex h-full w-full flex-col justify-center gap-1">
            <div className="text-sm font-semibold text-slate-600">
              Reporting date
            </div>
            <AssetInput
              className="h-9 w-full"
              queryKey="insight_dot"
              typeData="date"
              rangeDate={initialData.dates}
              queryVal={
                querys.insight_dot ||
                LibFormatNumberToDate(
                  initialData.dates[initialData.dates.length - 1],
                )
              }
              needQuery={true}
            >
              <CalendarDaysIcon className="text-slate-400" />
            </AssetInput>
            <div className="text-xs text-slate-500">
              {staleData
                ? `No data on this date. Showing last available: ${dataDate}`
                : `Compared with the previous ${totalDataPrv} days`}
            </div>
          </div>
        </AssetLayoutFix>
        <AssetLayoutFix className="h-full w-full md:col-span-2">
          <div className="grid h-full grid-cols-1 gap-3 sm:grid-cols-2">
            <AssetKpi
              label="Profit (day)"
              value={kpi.profit}
              previous={kpi.profitprv}
              baseline={baseline}
              format={fmtRupiah}
              status={statusProfit(kpi.profit)}
              statusLabel={kpi.profit >= 0 ? "Profit" : "Loss"}
              spark={spark("profit")}
              icon={<BadgeDollarSign />}
              hint="Total revenue minus total operating cost (cost/hr x flight hours) on the reporting date"
            />
            <AssetKpi
              label="Revenue vs cost / hr"
              value={kpi.rph}
              previous={kpi.rphprv}
              baseline={baseline}
              format={fmtRupiah}
              status={statusBreakEven(kpi.rph, kpi.cph)}
              statusLabel={
                kpi.rph >= kpi.cph
                  ? `Above cost by ${fmtPercent(margin)}`
                  : `Below cost by ${fmtPercent(Math.abs(margin))}`
              }
              spark={spark("rph")}
              icon={<Scale />}
              hint={`Revenue per flight hour. Cost per hour: ${fmtRupiah(kpi.cph)}. Below cost means each hour flown loses money.`}
            />
          </div>
        </AssetLayoutFix>
      </div>

      {/* Operational KPIs */}
      <div className="grid grid-cols-2 gap-3 lg:grid-cols-3 2xl:grid-cols-6">
        <AssetLayoutFix>
          <AssetKpi
            label="Profitable flights"
            value={kpi.profit_prstnc}
            previous={kpi.profit_prstncprv}
            baseline={baseline}
            format={fmtPercent}
            status={statusByTarget(
              kpi.profit_prstnc,
              KPI_TARGET.profitableFlights,
            )}
            spark={spark("profit_prstnc")}
            icon={<Wallet />}
            hint={`Share of flights with revenue/hr >= cost/hr. Target >= ${KPI_TARGET.profitableFlights.good}%`}
          />
        </AssetLayoutFix>
        <AssetLayoutFix>
          <AssetKpi
            label="Load factor"
            value={kpi.lf}
            previous={kpi.lfprv}
            baseline={baseline}
            format={fmtPercent}
            status={statusByTarget(kpi.lf, KPI_TARGET.lf)}
            spark={spark("lf")}
            icon={<Gauge />}
            hint={`Passengers / seats. Target >= ${KPI_TARGET.lf.good}%, watch below ${KPI_TARGET.lf.good}%, action below ${KPI_TARGET.lf.warning}%`}
          />
        </AssetLayoutFix>
        <AssetLayoutFix>
          <AssetKpi
            label="Cost / hr"
            value={kpi.cph}
            previous={kpi.cphprv}
            baseline={baseline}
            format={fmtRupiah}
            higherIsBetter={false}
            spark={spark("cph")}
            icon={<Scale />}
            hint="Operating cost per flight hour (lower is better)"
          />
        </AssetLayoutFix>
        <AssetLayoutFix>
          <AssetKpi
            label="Revenue / pax"
            value={kpi.rpp}
            previous={kpi.rppprv}
            baseline={baseline}
            format={fmtRupiah}
            spark={spark("rpp")}
            icon={<BadgeDollarSign />}
            hint="Average revenue per passenger"
          />
        </AssetLayoutFix>
        <AssetLayoutFix>
          <AssetKpi
            label="Passengers"
            value={kpi.pax}
            previous={kpi.paxprv}
            baseline={baseline}
            format={fmtInt}
            spark={spark("pax")}
            icon={<UsersRound />}
            hint="Passengers flown on the reporting date vs daily average"
          />
        </AssetLayoutFix>
        <AssetLayoutFix>
          <AssetKpi
            label="Flights operated"
            value={kpi.flight}
            previous={kpi.flightprv}
            baseline={baseline}
            format={fmtInt}
            spark={spark("flight")}
            icon={<PlaneTakeoff />}
            hint={`Flights operated. Flight hours: ${kpi.flh} (avg ${kpi.flhprv})`}
          />
        </AssetLayoutFix>
      </div>
    </div>
  );
}
