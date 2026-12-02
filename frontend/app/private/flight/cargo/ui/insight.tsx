"use client";

import AssetLayoutGrid, { AssetLayoutFix } from "@/assets/layout";
import AssetSegmented from "@/assets/segmented";
import { AssetSlotTick } from "@/assets/slottick";
import { fmtYymmdd } from "@/lib/kpi";
import { slotHours } from "@/lib/slot";
import {
  SwitchInsightAirline,
  SwitchInsightRegion,
} from "../../ui/insight/switch";
import {
  CARGO_METRIC,
  CargoInitialType,
  CargoInsightType,
  queryCargoType,
} from "../model";
import { CargoBars, CargoChartHead } from "./chart";
import { asMetric, fmtCargo } from "./format";
import CargoKpi from "./kpi";

const METRIC_OPTIONS = [
  { value: "rev", label: "Revenue" },
  { value: "cw", label: "Chargeable weight" },
  { value: "yield", label: "Revenue / kg" },
];

function Empty() {
  return (
    <div className="flex h-full w-full items-center justify-center text-sm text-slate-500">
      No cargo data for this view.
    </div>
  );
}

export default function CargoInsightView({
  querys,
  initial,
  data,
}: {
  querys: queryCargoType;
  initial: CargoInitialType;
  data: CargoInsightType;
}) {
  const trendMetric = asMetric(querys.trend_metric);
  const slotMetric = asMetric(querys.slot_metric);
  const slotPeriod = querys.slot_period === "monthly" ? "monthly" : "daily";
  const period = data.trend_period;
  const dataDate = data.kpi.date ? fmtYymmdd(data.kpi.date) : "";
  const slots = data.time_bucket[slotPeriod];
  const hasSlots = slots.some((s) => s.flight > 0);

  // Puncak tren untuk subjudul
  const peak = data.trend.length
    ? data.trend.reduce((a, b) => (b[trendMetric] > a[trendMetric] ? b : a))
    : undefined;
  const periodName =
    period === "weekly" ? "week" : period === "monthly" ? "month" : "day";

  return (
    <AssetLayoutGrid label="Cargo overview">
      <SwitchInsightAirline
        config={querys.airline_insight}
        airlines={initial.airlines}
      />
      <SwitchInsightRegion
        config={querys.region_insight}
        regions={initial.regions}
      />
      <CargoKpi
        querys={querys}
        initial={initial}
        kpi={data.kpi}
        trend={data.trend}
      />

      {/* Tren */}
      <div className="h-110">
        <AssetLayoutFix className="h-full w-full">
          <div className="flex h-full w-full flex-col">
            <CargoChartHead
              title={`${CARGO_METRIC[trendMetric].label} trend`}
              subtitle={
                peak && peak[trendMetric] > 0
                  ? `Per ${periodName} up to ${dataDate} · highest: ${peak.label} (${fmtCargo(trendMetric, peak[trendMetric])})`
                  : `Per ${periodName} up to ${dataDate}`
              }
            >
              <AssetSegmented
                queryKey="trend_metric"
                value={trendMetric}
                ariaLabel="Measure"
                options={METRIC_OPTIONS}
              />
              <AssetSegmented
                queryKey="trend_period"
                value={period}
                ariaLabel="Period"
                options={[
                  { value: "daily", label: "Daily" },
                  { value: "weekly", label: "Weekly" },
                  { value: "monthly", label: "Monthly" },
                ]}
              />
            </CargoChartHead>
            <div className="min-h-0 w-full flex-1">
              {data.trend.length ? (
                <CargoBars
                  id="cargoTrend"
                  data={data.trend}
                  labelKey="label"
                  metric={trendMetric}
                  showLabels={period !== "daily"}
                />
              ) : (
                <Empty />
              )}
            </div>
          </div>
        </AssetLayoutFix>
      </div>

      <div className="grid grid-cols-1 gap-3 xl:grid-cols-2">
        {/* Route teratas */}
        <div className="h-110">
          <AssetLayoutFix className="h-full w-full">
            <div className="flex h-full w-full flex-col">
              <CargoChartHead
                title="Top routes by revenue"
                subtitle={`Top 10 routes in the 30 days to ${dataDate}. Hover a bar for weight and revenue / kg.`}
              />
              <div className="min-h-0 w-full flex-1">
                {data.routes.length ? (
                  <CargoBars
                    id="cargoRoutes"
                    data={data.routes}
                    labelKey="key"
                    metric="rev"
                    horizontal
                    showLabels
                  />
                ) : (
                  <Empty />
                )}
              </div>
            </div>
          </AssetLayoutFix>
        </div>

        {/* Slot waktu keberangkatan */}
        <div className="h-110">
          <AssetLayoutFix className="h-full w-full">
            <div className="flex h-full w-full flex-col">
              <CargoChartHead
                title="Cargo by time of day"
                subtitle={`${CARGO_METRIC[slotMetric].label} per departure slot ${
                  slotPeriod === "daily"
                    ? `on ${dataDate}`
                    : `in the 30 days to ${dataDate}`
                }`}
              >
                <AssetSegmented
                  queryKey="slot_metric"
                  value={slotMetric}
                  ariaLabel="Measure"
                  options={METRIC_OPTIONS}
                />
                <AssetSegmented
                  queryKey="slot_period"
                  value={slotPeriod}
                  ariaLabel="Period"
                  options={[
                    { value: "daily", label: "Day" },
                    { value: "monthly", label: "30 days" },
                  ]}
                />
              </CargoChartHead>
              <div className="min-h-0 w-full flex-1">
                {hasSlots ? (
                  <CargoBars
                    id="cargoSlots"
                    data={slots}
                    labelKey="key"
                    metric={slotMetric}
                    showLabels
                    tick={AssetSlotTick}
                    tickHeight={36}
                    sublabel={(row) => slotHours(String(row.key))}
                  />
                ) : (
                  <Empty />
                )}
              </div>
            </div>
          </AssetLayoutFix>
        </div>
      </div>
    </AssetLayoutGrid>
  );
}
