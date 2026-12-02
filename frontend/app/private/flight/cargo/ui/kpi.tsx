"use client";

import { AssetInput } from "@/assets/input";
import { AssetLayoutFix } from "@/assets/layout";
import AssetKpi from "@/assets/kpi";
import { LibFormatNumberToDate } from "@/lib/format";
import { fmtInt, fmtRupiah, fmtYymmdd } from "@/lib/kpi";
import {
  BadgeDollarSign,
  CalendarDaysIcon,
  FileText,
  PlaneTakeoff,
  Scale,
  Weight,
} from "lucide-react";
import {
  CargoInitialType,
  CargoKpiType,
  CargoTrendType,
  queryCargoType,
} from "../model";
import { fmtCargo } from "./format";

export default function CargoKpi({
  querys,
  initial,
  kpi,
  trend,
}: {
  querys: queryCargoType;
  initial: CargoInitialType;
  kpi: CargoKpiType;
  trend: CargoTrendType[];
}) {
  const baseline = `${kpi.days}-day avg`;
  // Sparkline hanya bermakna untuk tren harian
  const daily =
    querys.trend_period !== "weekly" && querys.trend_period !== "monthly";
  const spark = (key: "rev" | "cw" | "yield" | "flight" | "awb") =>
    daily ? trend.map((t) => t[key]) : undefined;
  const lastDate = initial.dates[initial.dates.length - 1];
  const requested = querys.insight_dot;
  const stale =
    kpi.date > 0 && requested && LibFormatNumberToDate(kpi.date) !== requested;

  return (
    <div className="flex flex-col gap-3">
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
              rangeDate={initial.dates}
              queryVal={
                querys.insight_dot ||
                (lastDate ? LibFormatNumberToDate(lastDate) : "")
              }
              needQuery={true}
            >
              <CalendarDaysIcon className="text-slate-400" />
            </AssetInput>
            <div className="text-xs text-slate-500">
              {stale
                ? `No cargo on this date. Showing last available: ${fmtYymmdd(kpi.date)}`
                : `Compared with the daily average of the previous ${kpi.days} days`}
            </div>
          </div>
        </AssetLayoutFix>
        <AssetLayoutFix className="h-full w-full md:col-span-2">
          <div className="grid h-full grid-cols-1 gap-3 sm:grid-cols-2">
            <AssetKpi
              label="Cargo revenue (day)"
              value={kpi.now.rev}
              previous={kpi.prev.rev}
              baseline={baseline}
              format={fmtRupiah}
              spark={spark("rev")}
              icon={<BadgeDollarSign />}
              hint="Total IDR prorated revenue of all cargo flown on the reporting date"
            />
            <AssetKpi
              label="Chargeable weight (day)"
              value={kpi.now.cw}
              previous={kpi.prev.cw}
              baseline={baseline}
              format={(v) => fmtCargo("cw", v)}
              spark={spark("cw")}
              icon={<Weight />}
              hint="Chargeable weight carried. Split shipments count only the pieces on each flight: chargeable weight x (pieces / total pieces)"
            />
          </div>
        </AssetLayoutFix>
      </div>
      <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
        <AssetLayoutFix>
          <AssetKpi
            label="Revenue / kg"
            value={kpi.now.yield}
            previous={kpi.prev.yield}
            baseline={baseline}
            format={fmtRupiah}
            spark={spark("yield")}
            icon={<Scale />}
            hint="Average cargo revenue per chargeable kilogram (yield)"
          />
        </AssetLayoutFix>
        <AssetLayoutFix>
          <AssetKpi
            label="Flights with cargo"
            value={kpi.now.flight}
            previous={kpi.prev.flight}
            baseline={baseline}
            format={fmtInt}
            spark={spark("flight")}
            icon={<PlaneTakeoff />}
            hint="Number of flights that carried cargo"
          />
        </AssetLayoutFix>
        <AssetLayoutFix>
          <AssetKpi
            label="Air waybills"
            value={kpi.now.awb}
            previous={kpi.prev.awb}
            baseline={baseline}
            format={fmtInt}
            spark={spark("awb")}
            icon={<FileText />}
            hint="Number of AWB per flight segment (a connecting shipment counts on each flight)"
          />
        </AssetLayoutFix>
      </div>
    </div>
  );
}
