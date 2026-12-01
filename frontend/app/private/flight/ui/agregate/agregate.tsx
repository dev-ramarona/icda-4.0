"use client";

import AssetLayoutGrid from "@/assets/layout";
import AssetPagination from "@/assets/pagination";
import { agregatesType, queryFlightType } from "../../models/model";
import TableAgregate from "./table";
import SearchAgregates from "./search";

export default function Agregate({
  querys,
  dataAgregates,
  totalAgregates,
  canDownload,
}: {
  querys: queryFlightType;
  dataAgregates: agregatesType[];
  totalAgregates: number;
  canDownload?: boolean;
}) {
  return (
    <AssetLayoutGrid label="Flight list">
      <SearchAgregates querys={querys} canDownload={canDownload} />
      <TableAgregate arrayObj={dataAgregates} />
      <AssetPagination
        currentPage={Number(querys.page) || 1}
        limit={Number(querys.limit) || 10}
        total={totalAgregates}
        queryKey="page"
      />
    </AssetLayoutGrid>
  );
}
