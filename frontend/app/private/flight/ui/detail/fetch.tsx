import { ListDetailFormats, ListDetails } from "../../handlers/flight";
import { queryFlightType } from "../../models/model";
import Detail from "./detail";

export default async function FetchDetail({
  querys,
  verifyPermit,
  downloadSubs = [],
  sub,
}: {
  querys: queryFlightType;
  verifyPermit?: boolean;
  downloadSubs?: string[]; // sub format (REVENUE/MANIFEST) yang boleh di-download
  sub?: "REVENUE" | "MANIFEST"; // halaman Revenue / Manifest: hanya format sub ini
}) {
  if (verifyPermit) return null;
  const all = await ListDetailFormats();
  const options = sub
    ? { ...all, formats: all.formats.filter((f) => f.sub === sub) }
    : all;
  if (options.formats.length === 0) return null;
  const res = await ListDetails(querys, options);
  return (
    <Detail
      // fix=1 (tombol Fix errors): komponen dibuat ulang supaya panel upload terbuka
      key={querys.fix === "1" ? `fix-${res.format.key}` : "view"}
      querys={querys}
      formats={options.formats}
      format={res.format}
      columns={res.columns}
      rows={res.details.data}
      total={res.details.total}
      date={res.date}
      rangeDate={
        options.first_date && options.last_date
          ? [options.first_date, options.last_date]
          : undefined
      }
      error={res.error}
      canDownload={!!res.format.key && downloadSubs.includes(res.format.sub)}
    />
  );
}
