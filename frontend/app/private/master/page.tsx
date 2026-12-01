import AssetHeader from "@/assets/header";
import { ListMasterData, ListMasterTables } from "./handlers/master";
import { queryMasterType } from "./models/model";
import Master from "./ui/master";

export default async function Page(props: {
  searchParams: Promise<queryMasterType>;
}) {
  const querys = await props.searchParams;
  const tables = await ListMasterTables();

  const header = (
    <AssetHeader
      title="Master data"
      desc="Reference data used to process flight, fare and tax records"
    />
  );
  if (tables.length === 0)
    return (
      <main className="min-h-fit">
        {header}
        <div className="flex h-40 items-center justify-center text-slate-500">
          You do not have access to any master data table.
        </div>
      </main>
    );

  const table =
    tables.find((t) => t.sub === String(querys.table ?? "").toUpperCase()) ??
    tables[0];
  const res = await ListMasterData(table.sub, querys);

  return (
    <main className="min-h-fit">
      {header}
      <Master
        tables={tables}
        table={table}
        rows={res.data}
        total={res.total}
        error={res.error}
        querys={querys}
      />
    </main>
  );
}
