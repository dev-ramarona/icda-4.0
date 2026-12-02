import { GroupInsight, GroupReport } from "../../handlers/flight";
import { initialsType, queryFlightType } from "../../models/model";
import Insight from "./insight";

export default async function FetchInsight({
  querys,
  verifyPermit,
  initialData,
  canDownload,
}: {
  querys: queryFlightType;
  verifyPermit?: boolean;
  initialData: initialsType;
  canDownload?: boolean;
}) {
  // Dijalankan paralel, bukan berurutan
  if (verifyPermit) return null;
  const [resInsight, resReport] = await Promise.all([
    GroupInsight(querys, initialData),
    GroupReport(querys, initialData),
  ]);
  return (
    <Insight
      querys={querys}
      dataInsight={resInsight}
      dataReport={resReport}
      initialData={initialData}
      canDownload={canDownload}
    />
  );
}
