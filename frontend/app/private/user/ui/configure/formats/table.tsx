import { formatsType } from "../../../models/model";
import TableConfig from "../table";

export default function TableFormats({
  arrayObj,
  actionSet,
}: {
  arrayObj: formatsType[];
  actionSet?: React.Dispatch<React.SetStateAction<formatsType | undefined>>;
}) {
  return (
    <TableConfig
      rows={arrayObj}
      onEdit={actionSet ? (row: formatsType) => actionSet(row) : undefined}
      emptyText="No formats found."
    />
  );
}
