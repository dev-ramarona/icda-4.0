import { ListAgregates, ListReport, reportParams } from "../../handlers/flight";
import { initialsType, queryFlightType } from "../../models/model";
import Agregate from "./agregate";

export default async function FetchAgregate({
  querys,
  initialData,
  verifyPermit,
  canDownload,
}: {
  querys: queryFlightType;
  initialData: initialsType;
  verifyPermit?: boolean;
  canDownload?: boolean;
}) {
  if (verifyPermit) return null;

  // Per flight number: semua kelompok sekaligus (urut & halaman di browser)
  if (querys.view_agregate === "number") {
    const report = await ListReport(querys, initialData);
    return (
      <Agregate
        querys={querys}
        dataAgregates={[]}
        totalAgregates={0}
        canDownload={canDownload}
        report={report}
        reportQuery={reportParams(querys, initialData)}
      />
    );
  }

  const resAgregates = await ListAgregates(querys);
  return (
    <Agregate
      querys={querys}
      dataAgregates={resAgregates.data}
      totalAgregates={resAgregates.total}
      canDownload={canDownload}
    />
  );
}
