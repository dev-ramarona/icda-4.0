import { accountsType } from "../../../models/model";
import TableConfig from "../table";

export default function TableAccounts({
  arrayObj,
  actionSet,
}: {
  arrayObj: accountsType[];
  actionSet?: React.Dispatch<React.SetStateAction<accountsType | undefined>>;
}) {
  return (
    <TableConfig
      rows={arrayObj}
      onEdit={
        actionSet
          ? (row: accountsType) => actionSet({ ...row, password: "" })
          : undefined
      }
      emptyText="No accounts found."
    />
  );
}
