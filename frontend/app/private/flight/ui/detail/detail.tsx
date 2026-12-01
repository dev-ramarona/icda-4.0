"use client";

import AssetLayoutGrid from "@/assets/layout";
import AssetPagination from "@/assets/pagination";
import AssetSegmented from "@/assets/segmented";
import {
  detailColumnType,
  detailFormatType,
  queryFlightType,
} from "../../models/model";
import TableDetail from "./table";
import SearchDetail from "./search";

export default function Detail({
  querys,
  formats,
  format,
  columns,
  rows,
  total,
  date,
  rangeDate,
  error,
  canDownload,
}: {
  querys: queryFlightType;
  formats: detailFormatType[];
  format: detailFormatType;
  columns: detailColumnType[];
  rows: Record<string, unknown>[];
  total: number;
  date: string;
  rangeDate?: number[]; // [min, max] yymmdd untuk input tanggal
  error?: string;
  canDownload?: boolean;
}) {
  // Format dikelompokkan per sub (Revenue / Manifest)
  const subs = [...new Set(formats.map((f) => f.sub))];
  return (
    <AssetLayoutGrid label="Passenger detail">
      <div className="flex flex-col gap-2">
        {subs.map((sub) => (
          <div key={sub} className="flex flex-col items-center gap-1">
            <div className="text-xs font-semibold text-slate-500">
              {sub.charAt(0) + sub.slice(1).toLowerCase()} formats
            </div>
            <AssetSegmented
              queryKey="detail_format"
              value={format.key}
              ariaLabel={`${sub} detail format`}
              resetQuery={{ page_detail: null }}
              options={formats
                .filter((f) => f.sub === sub)
                .map((f) => ({ value: f.key, label: f.title }))}
            />
          </div>
        ))}
      </div>
      {/* key: form di-reset ulang tiap query tanggal berubah (search / reset) */}
      <SearchDetail
        key={`${querys.dot_start_detail}|${querys.dot_end_detail}|${date}`}
        querys={querys}
        date={date}
        rangeDate={rangeDate}
        downloadFormat={canDownload ? format.key : undefined}
      />
      <TableDetail
        columns={columns}
        rows={rows}
        emptyText={error || "No passengers found. Try changing the filters."}
      />
      <AssetPagination
        currentPage={Number(querys.page_detail) || 1}
        limit={20}
        total={total}
        queryKey="page_detail"
      />
    </AssetLayoutGrid>
  );
}
