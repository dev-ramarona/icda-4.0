import Link from "next/link";
import { TriangleAlert } from "lucide-react";
import { fmtDayLong, ymdToDate } from "./lib";

// Tanggal dipilih setelah data Join Flight terakhir: flight yang dioperasikan
// bersama flight lain masih dihitung terpisah (flight, jam terbang dan cost
// terlalu tinggi). Tanggal ini juga tidak dipakai untuk rata-rata & trend.
export function JoinPendingNote({
  date,
  ready,
  canUpload,
}: {
  date: Date;
  ready: number; // yymmdd data join terakhir
  canUpload: boolean; // boleh upload Join Flight
}) {
  return (
    <div className="px-3 pt-3">
      <div
        role="status"
        className="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-amber-50 px-3 py-2 text-sm text-amber-900 ring-1 ring-amber-200"
      >
        <span className="flex items-start gap-2">
          <TriangleAlert
            className="mt-0.5 h-4 w-4 shrink-0 text-amber-600"
            aria-hidden="true"
          />
          <span>
            <b>Join flight data for {fmtDayLong(date)} is not uploaded yet</b>{" "}
            (latest: {fmtDayLong(ymdToDate(ready))}). Flights operated together
            are still counted separately, so flights, flight hours and cost are
            too high. This date is left out of averages and trends.
          </span>
        </span>
        {canUpload && (
          <Link
            href="/private/master/joinflight?upload=1"
            className="inline-flex h-8 shrink-0 items-center rounded-lg bg-amber-600 px-3 text-xs font-semibold text-white duration-200 hover:bg-amber-700"
          >
            Upload join flight
          </Link>
        )}
      </div>
    </div>
  );
}
