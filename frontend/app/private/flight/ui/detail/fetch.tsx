import { ListDetailFormats, ListDetails } from "../../handlers/flight";
import { queryFlightType } from "../../models/model";
import Detail from "./detail";

export default async function FetchDetail({
  querys,
  verifyPermit,
  downloadSubs = [],
}: {
  querys: queryFlightType;
  verifyPermit?: boolean;
  downloadSubs?: string[]; // sub format (REVENUE/MANIFEST) yang boleh di-download
}) {
  if (verifyPermit) return null;
  const options = await ListDetailFormats();
  if (options.formats.length === 0) return null;
  const res = await ListDetails(querys, options);
  return (
    <Detail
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
