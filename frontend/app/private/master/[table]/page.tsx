import { redirect } from "next/navigation";
import { ListMasterData, ListMasterTables } from "../handlers/master";
import MasterView from "../ui/view";

export async function generateMetadata(props: {
  params: Promise<{ table: string }>;
}) {
  const { table: sub } = await props.params;
  const table = (await ListMasterTables()).find(
    (t) => t.sub === sub.toUpperCase(),
  );
  return { title: `${table?.title ?? "Table"} · Master data` };
}

// /private/master/<tabel>: tabel yang tidak ada / tidak boleh dilihat
// dialihkan ke daftar tabel
export default async function Page(props: {
  params: Promise<{ table: string }>;
  searchParams: Promise<Record<string, string | undefined>>;
}) {
  const [{ table: sub }, q] = await Promise.all([
    props.params,
    props.searchParams,
  ]);
  const tables = await ListMasterTables();
  const table = tables.find((t) => t.sub === sub.toUpperCase());
  if (!table) redirect("/private/master");
  const querys = {
    search: q.search ?? "",
    date_start: q.date_start ?? "",
    date_end: q.date_end ?? "",
    page: Number(q.page) || 1,
    limit: Number(q.limit) || 20,
  };
  const res = await ListMasterData(table.sub, querys);
  return (
    <MasterView
      tables={tables}
      table={table}
      rows={res.data}
      total={res.total}
      error={res.error}
      querys={querys}
      // ?upload=1 (tombol pintas di Flight Revenue): panel upload langsung terbuka
      openUpload={q.upload === "1"}
    />
  );
}
