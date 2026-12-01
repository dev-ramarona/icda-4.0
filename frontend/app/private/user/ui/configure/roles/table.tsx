import { rolesType } from "../../../models/model";
import TableConfig from "../table";

export default function TableRoles({
  arrayObj,
  actionSet,
}: {
  arrayObj: rolesType[];
  actionSet?: React.Dispatch<React.SetStateAction<rolesType | undefined>>;
}) {
  return (
    <TableConfig
      rows={arrayObj}
      onEdit={actionSet ? (row: rolesType) => actionSet(row) : undefined}
      emptyText="No roles found."
    />
  );
}
