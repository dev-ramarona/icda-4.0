import { permitsType } from "../../../models/model";
import TableConfig from "../table";

export default function TablePermits({
  arrayObj,
  actionSet,
}: {
  arrayObj: permitsType[];
  actionSet?: React.Dispatch<React.SetStateAction<permitsType | undefined>>;
}) {
  return (
    <TableConfig
      rows={arrayObj}
      onEdit={actionSet ? (row: permitsType) => actionSet(row) : undefined}
      emptyText="No permits found."
    />
  );
}
