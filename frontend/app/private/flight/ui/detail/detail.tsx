"use client";

import AssetLayoutGrid from "@/assets/layout";
import AssetPagination from "@/assets/pagination";
import {
  detailColumnType,
  detailFormatType,
  queryFlightType,
} from "../../models/model";
import TableDetail from "./table";
import SearchDetail from "./search";
import { FixUploadButton, FixUploadPanel } from "./upload";
import DetailFormatPicker from "./formats";
import { useEffect, useState } from "react";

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
  // Panel upload perbaikan (format Error + permit upload)
  const fixable = !!format.can_upload;
  const fromFix = querys.fix === "1";
  const [fixOpen, fixOpenSet] = useState(fromFix && fixable);
  // Dari tombol Fix errors: gulir ke bagian Detail (tabel + panel upload)
  useEffect(() => {
    if (fromFix)
      document
        .getElementById("detail")
        ?.scrollIntoView({ behavior: "smooth", block: "start" });
  }, [fromFix]);
  return (
    <AssetLayoutGrid label="Passenger detail">
      <div className="flex justify-center px-3">
        <DetailFormatPicker
          formats={formats}
          value={format.key}
          dateStart={date}
          dateEnd={querys.dot_end_detail || date}
        />
      </div>
      {/* key: form di-reset ulang tiap query tanggal berubah (search / reset).
          Upload fixes di samping Download: download -> perbaiki -> upload */}
      <SearchDetail
        key={`${querys.dot_start_detail}|${querys.dot_end_detail}|${date}`}
        querys={querys}
        date={date}
        rangeDate={rangeDate}
        downloadFormat={canDownload ? format.key : undefined}
        actions={
          fixable && (
            <FixUploadButton
              open={fixOpen}
              onToggle={() => fixOpenSet((v) => !v)}
            />
          )
        }
      />
      {fixable && fixOpen && (
        <FixUploadPanel
          key={format.key}
          format={format}
          onClose={() => fixOpenSet(false)}
        />
      )}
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
