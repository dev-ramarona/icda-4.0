"use client";

import AssetLayoutGrid from "@/assets/layout";
import AssetPagination from "@/assets/pagination";
import { AssetSectionBusy } from "@/assets/loading";
import { DetailData, DetailQuery, detailPageParams } from "../../models/model";
import { ActionLoadDetail } from "../../handlers/detail-action";
import TableDetail from "./table";
import SearchDetail from "./search";
import { FixUploadButton, FixUploadPanel } from "./upload";
import DetailFormatPicker from "./formats";
import { useEffect, useRef, useState } from "react";

export type DetailGo = (params: Record<string, string | null>) => void;

// Tabel detail berdiri sendiri: ganti format, filter atau halaman hanya
// memuat data detail (server action) dan menulis query ke URL tanpa
// navigasi, jadi insight / aggregates / chart di halaman tidak dimuat ulang.
// Link tetap bisa dibagikan: render server membaca query yang sama.
export default function Detail({
  sub,
  query,
  initial,
  fromFix,
  downloadSubs,
}: {
  sub?: "REVENUE" | "MANIFEST";
  query: DetailQuery;
  initial: DetailData;
  fromFix: boolean; // dibuka dari tombol Fix errors
  downloadSubs: string[];
}) {
  const [data, dataSet] = useState(initial);
  const [q, qSet] = useState(query);
  const [pending, pendingSet] = useState(false);
  const seq = useRef(0);
  // Render server baru (mis. filter atas halaman berubah): pakai datanya
  const [synced, syncedSet] = useState(initial);
  if (synced !== initial) {
    syncedSet(initial);
    dataSet(initial);
    qSet(query);
    pendingSet(false);
  }

  const load = async (next: DetailQuery) => {
    const id = ++seq.current;
    pendingSet(true);
    try {
      const res = await ActionLoadDetail(next, sub);
      if (id !== seq.current) return; // sudah ada permintaan yang lebih baru
      if (res) dataSet(res);
    } catch {
      if (id === seq.current)
        dataSet((d) => ({
          ...d,
          rows: [],
          total: 0,
          error: "Server not available",
        }));
    } finally {
      if (id === seq.current) pendingSet(false);
    }
  };

  const go: DetailGo = (params) => {
    const next: DetailQuery = { ...q };
    const url = new URLSearchParams(window.location.search);
    for (const [key, value] of Object.entries(params)) {
      if (value === null || value === "") {
        delete next[key as keyof DetailQuery];
        url.delete(key);
      } else {
        next[key as keyof DetailQuery] = value;
        url.set(key, value);
      }
    }
    qSet(next);
    const search = url.toString();
    window.history.replaceState(
      null,
      "",
      search
        ? `${window.location.pathname}?${search}`
        : window.location.pathname,
    );
    load(next);
  };

  const { format, date } = data;
  // Panel upload perbaikan (format Error + permit upload)
  const fixable = !!format.can_upload;
  const [fixOpen, fixOpenSet] = useState(fromFix && fixable);
  // Dari tombol Fix errors: gulir ke bagian Detail (tabel + panel upload)
  useEffect(() => {
    if (fromFix)
      document
        .getElementById("detail")
        ?.scrollIntoView({ behavior: "smooth", block: "start" });
  }, [fromFix]);
  const canDownload = !!format.key && downloadSubs.includes(format.sub);

  return (
    <AssetLayoutGrid label="Passenger detail">
      <div className="flex justify-center px-3">
        <DetailFormatPicker
          formats={data.formats}
          value={format.key}
          dateStart={date}
          dateEnd={q.dot_end_detail || date}
          page={detailPageParams(q)}
          pending={pending}
          onChange={(key) => go({ detail_format: key, page_detail: null })}
        />
      </div>
      {/* key: form di-reset ulang tiap query tanggal berubah (search / reset).
          Upload fixes di samping Download: download -> perbaiki -> upload */}
      <SearchDetail
        key={`${q.dot_start_detail}|${q.dot_end_detail}|${date}`}
        querys={q}
        date={date}
        rangeDate={data.rangeDate}
        downloadFormat={canDownload ? format.key : undefined}
        onQuery={go}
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
      <AssetSectionBusy
        busy={pending}
        text="Loading passengers…"
        className="flex flex-col gap-3"
      >
        <TableDetail
          columns={data.columns}
          rows={data.rows}
          emptyText={
            data.error || "No passengers found. Try changing the filters."
          }
        />
        <AssetPagination
          currentPage={Number(q.page_detail) || 1}
          limit={20}
          total={data.total}
          queryKey="page_detail"
          onPage={(page) => go({ page_detail: String(page) })}
        />
      </AssetSectionBusy>
    </AssetLayoutGrid>
  );
}
