"use client";

import AssetLayoutGrid from "@/assets/layout";
import {
  FlightReportType,
  initialsType,
  InsightType,
  queryFlightType,
} from "../../models/model";
import ChartInsight from "./chart/chart";
import CardInsight from "./card";
import ReportInsight from "./report";
import { SwitchInsightAirline, SwitchInsightRegion } from "./switch";

export default function Insight({
  querys,
  initialData,
  dataInsight,
  dataReport,
  canDownload,
}: {
  querys: queryFlightType;
  initialData: initialsType;
  dataInsight: InsightType;
  dataReport: FlightReportType | null;
  canDownload?: boolean;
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
      <CardInsight
        querys={querys}
        initialData={initialData}
        totalDataPrv={Math.max(dataInsight.trend_revph.length - 1, 0)}
        dataInsight={dataInsight.card_kpi}
        trend={dataInsight.trend_revph}
      />
      <ChartInsight querys={querys} dataInsight={dataInsight} />
      <ReportInsight
        querys={querys}
        initialData={initialData}
        data={dataReport}
        canDownload={canDownload}
      />
    </AssetLayoutGrid>
  );
}
