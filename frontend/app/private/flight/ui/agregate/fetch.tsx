import { ListAgregates } from "../../handlers/flight";
import { queryFlightType } from "../../models/model";
import Agregate from "./agregate";

export default async function FetchAgregate({
  querys,
  verifyPermit,
}: {
  querys: queryFlightType;
  verifyPermit?: boolean;
}) {
  if (verifyPermit) return null;
  const resAgregates = await ListAgregates(querys);
  return (
    <Agregate
      querys={querys}
      dataAgregates={resAgregates.data}
      totalAgregates={resAgregates.total}
    />
  );
}
