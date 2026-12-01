"use client";

import { useState } from "react";
import {
  AssetLayoutScrolly,
  AssetLayoutTable,
  AssetLayoutTbodym,
  AssetLayoutThead,
} from "@/assets/layout";
import { agregatesType } from "../../models/model";
import { AssetCell } from "@/assets/cell";
import { AssetStatus } from "@/assets/status";
import { statusBreakEven } from "@/lib/kpi";

// Columns management needs first; the rest are behind "Show all columns"
const KEY_COLUMNS: (keyof agregatesType)[] = [
  "date_operating",
  "airline_operating",
  "flight_number_operating",
  "route_operating",
  "time_bucket_operating",
  "aircraft_type",
  "total_passenger",
  "total_seat_configuration",
  "load_factor",
  "flight_hour",
  "total_revenue",
  "total_cost",
  "revenue_perhour",
  "cost_perhour",
];

export default function TableAgregate({
  arrayObj,
}: {
  arrayObj: agregatesType[];
}) {
  const [showAll, showAllSet] = useState(false);

  if (!arrayObj || arrayObj.length === 0)
    return (
      <AssetLayoutScrolly className="h-40 p-3">
        <div className="flex h-full items-center justify-center text-slate-500">
          No flights found. Try changing the search filters.
        </div>
      </AssetLayoutScrolly>
    );

  const allKeys = Object.keys(arrayObj[0]) as (keyof agregatesType)[];
  const keys = showAll
    ? [
        ...KEY_COLUMNS.filter((k) => allKeys.includes(k)),
        ...allKeys.filter((k) => !KEY_COLUMNS.includes(k)),
      ]
    : KEY_COLUMNS.filter((k) => allKeys.includes(k));
  const head = Object.fromEntries([...keys, "result"].map((k) => [k, ""]));

  return (
    <div className="flex flex-col gap-1">
      <div className="flex justify-end px-1">
        <button
          type="button"
          onClick={() => showAllSet((v) => !v)}
          className="cursor-pointer rounded-md px-2 py-1 text-xs font-semibold text-sky-800 hover:bg-white"
        >
          {showAll
            ? "Show key columns only"
            : `Show all columns (${allKeys.length})`}
        </button>
      </div>
      <AssetLayoutScrolly className="h-120 p-3">
        <AssetLayoutTable>
          <AssetLayoutThead object={head} />
          <tbody>
            {arrayObj.map((row, idx) => {
              const status = statusBreakEven(
                row.revenue_perhour,
                row.cost_perhour,
              );
              return (
                <tr key={row.primary_key || idx} className="hover:bg-white/60">
                  {keys.map((key) => (
                    <AssetLayoutTbodym key={key}>
                      <AssetCell name={key} value={row[key]} />
                    </AssetLayoutTbodym>
                  ))}
                  <AssetLayoutTbodym>
                    {status === "none" ? (
                      <span className="text-slate-400">-</span>
                    ) : (
                      <AssetStatus
                        status={status === "critical" ? "critical" : "good"}
                        label={status === "critical" ? "Loss" : "Profit"}
                        size="xs"
                      />
                    )}
                  </AssetLayoutTbodym>
                </tr>
              );
            })}
          </tbody>
        </AssetLayoutTable>
      </AssetLayoutScrolly>
    </div>
  );
}
