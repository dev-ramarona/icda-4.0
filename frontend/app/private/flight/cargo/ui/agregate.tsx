"use client";

import { useState } from "react";
import AssetLayoutGrid, {
  AssetLayoutScrolly,
  AssetLayoutTable,
  AssetLayoutTbodym,
  AssetLayoutThead,
} from "@/assets/layout";
import AssetPagination from "@/assets/pagination";
import { AssetCell } from "@/assets/cell";
import SearchAgregates from "../../ui/agregate/search";
import { CargoRowType, queryCargoType } from "../model";

// Kolom utama; sisanya lewat "Show all columns"
const KEY_COLUMNS: (keyof CargoRowType)[] = [
  "date_operating",
  "airline_operating",
  "flight_number_operating",
  "route_operating",
  "time_bucket_operating",
  "aircraft_type",
  "total_awb",
  "total_chargeable_weight",
  "total_revenue",
  "revenue_perkg",
];
const EXTRA_COLUMNS: (keyof CargoRowType)[] = [
  "day_operating",
  "region",
  "registration",
  "total_pieces",
  "total_gross_weight",
  "primary_key",
];

export default function CargoAgregate({
  querys,
  rows,
  total,
  canDownload,
}: {
  querys: queryCargoType;
  rows: CargoRowType[];
  total: number;
  canDownload?: boolean;
}) {
  const [showAll, showAllSet] = useState(false);
  const keys = showAll ? [...KEY_COLUMNS, ...EXTRA_COLUMNS] : KEY_COLUMNS;

  return (
    <AssetLayoutGrid label="Cargo per flight">
      <SearchAgregates
        querys={querys}
        canDownload={canDownload}
        downloadTarget="flight-cargo"
      />
      {rows.length === 0 ? (
        <AssetLayoutScrolly className="h-40 p-3">
          <div className="flex h-full items-center justify-center text-slate-500">
            No cargo flights found. Try changing the search filters.
          </div>
        </AssetLayoutScrolly>
      ) : (
        <div className="flex flex-col gap-1">
          <div className="flex justify-end px-1">
            <button
              type="button"
              onClick={() => showAllSet((v) => !v)}
              className="cursor-pointer rounded-md px-2 py-1 text-xs font-semibold text-sky-800 hover:bg-white"
            >
              {showAll
                ? "Show key columns only"
                : `Show all columns (${KEY_COLUMNS.length + EXTRA_COLUMNS.length})`}
            </button>
          </div>
          <AssetLayoutScrolly className="h-120 p-3">
            <AssetLayoutTable>
              <AssetLayoutThead
                object={Object.fromEntries(keys.map((k) => [k, ""]))}
              />
              <tbody>
                {rows.map((row) => (
                  <tr key={row.cargo_key} className="hover:bg-white/60">
                    {keys.map((key) => (
                      <AssetLayoutTbodym key={key}>
                        <AssetCell name={key} value={row[key]} />
                      </AssetLayoutTbodym>
                    ))}
                  </tr>
                ))}
              </tbody>
            </AssetLayoutTable>
          </AssetLayoutScrolly>
        </div>
      )}
      <AssetPagination
        currentPage={Number(querys.page) || 1}
        limit={Number(querys.limit) || 10}
        total={total}
        queryKey="page"
      />
    </AssetLayoutGrid>
  );
}
