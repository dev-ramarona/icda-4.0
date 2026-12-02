"use client";

import AssetLayoutGrid from "@/assets/layout";
import { initialsType, InsightType, queryFlightType } from "../../models/model";
import ChartInsight from "./chart/chart";
import CardInsight from "./card";
import {
  SwitchInsightAirline,
  SwitchInsightRegion,
  SwitchInsightRoute,
} from "./switch";

export default function Insight({
  querys,
  initialData,
  dataInsight,
}: {
  querys: queryFlightType;
  initialData: initialsType;
  dataInsight: InsightType;
}) {
  return (
    <AssetLayoutGrid label="Performance overview">
      <SwitchInsightAirline
        config={querys.airline_insight}
        airlines={initialData.airlines}
      />
      <SwitchInsightRegion
        config={querys.region_insight}
        regions={initialData.regions}
      />
      <SwitchInsightRoute
        config={querys.route_insight}
        routes={dataInsight.routes ?? []}
      />
      <CardInsight
        querys={querys}
        initialData={initialData}
        totalDataPrv={Math.max(dataInsight.trend_revph.length - 1, 0)}
        dataInsight={dataInsight.card_kpi}
        trend={dataInsight.trend_revph}
      />
      <ChartInsight querys={querys} dataInsight={dataInsight} />
    </AssetLayoutGrid>
  );
}
