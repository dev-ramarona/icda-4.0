"use client";

import AssetLayoutGrid from "@/assets/layout";
import AssetPagination from "@/assets/pagination";
import AssetSegmented from "@/assets/segmented";
import {
  agregatesType,
  FlightReportType,
  queryFlightType,
} from "../../models/model";
import TableAgregate from "./table";
import SearchAgregates from "./search";
import GroupAgregate from "./group";

export default function Agregate({
  querys,
  dataAgregates,
  totalAgregates,
  canDownload,
  report,
  reportQuery,
}: {
  querys: queryFlightType;
  dataAgregates: agregatesType[];
  totalAgregates: number;
  canDownload?: boolean;
  // Hanya ada di tampilan per flight number
  report?: { data: FlightReportType | null; error?: string };
  reportQuery?: Record<string, string>;
}) {
  const byNumber = querys.view_agregate === "number";
  return (
    <AssetLayoutGrid label="Flight list">
      <div className="flex justify-center">
        <AssetSegmented
          queryKey="view_agregate"
          value={byNumber ? "number" : "flight"}
          ariaLabel="Flight list view"
          resetQuery={{ page: null }}
          options={[
            { value: "flight", label: "Per flight" },
            { value: "number", label: "Per flight number" },
          ]}
        />
      </div>
      <SearchAgregates
        querys={querys}
        canDownload={canDownload}
        downloadTarget={byNumber ? "flight-report" : "flight-agregates"}
        downloadParams={byNumber ? reportQuery : undefined}
      />
      {byNumber ? (
        <GroupAgregate report={report} />
      ) : (
        <>
          <TableAgregate arrayObj={dataAgregates} />
          <AssetPagination
            currentPage={Number(querys.page) || 1}
            limit={Number(querys.limit) || 10}
            total={totalAgregates}
            queryKey="page"
          />
        </>
      )}
    </AssetLayoutGrid>
  );
}
