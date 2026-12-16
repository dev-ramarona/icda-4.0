import { LoadDetail } from "../../handlers/flight";
import { pickDetailQuery, queryFlightType } from "../../models/model";
import Detail from "./detail";

// Render pertama tabel detail (di dalam <Suspense> halaman, jadi tidak
// menunggu / ditunggu chart). Ganti format, filter atau halaman detail
// setelah itu dimuat oleh Detail sendiri lewat server action.
export default async function FetchDetail({
  querys,
  downloadSubs = [],
  sub,
}: {
  querys: queryFlightType;
  downloadSubs?: string[]; // sub format (REVENUE/MANIFEST) yang boleh di-download
  sub?: "REVENUE" | "MANIFEST"; // halaman Revenue / Manifest: hanya format sub ini
}) {
  const query = pickDetailQuery(querys);
  const data = await LoadDetail(query, sub);
  if (!data) return null;
  const fix = querys.fix === "1";
  return (
    <Detail
      // fix=1 (tombol Fix errors): komponen dibuat ulang supaya panel upload terbuka
      key={fix ? `fix-${data.format.key}` : "view"}
      sub={sub}
      query={query}
      initial={data}
      fromFix={fix}
      downloadSubs={downloadSubs}
    />
  );
}
