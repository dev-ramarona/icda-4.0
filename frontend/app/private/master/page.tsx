import AssetLayoutGrid from "@/assets/layout";
import { redirect } from "next/navigation";
import { ListMasterTables } from "./handlers/master";
import MasterCards from "./ui/cards";
import { tableHref } from "./ui/tables";

// /private/master = daftar tabel yang boleh dilihat.
// Link lama ?table=<SUB> dialihkan ke /private/master/<sub>.
export default async function Page(props: {
  searchParams: Promise<Record<string, string | undefined>>;
}) {
  const q = await props.searchParams;
  if (q.table) {
    const keep = new URLSearchParams();
    for (const k of ["search", "date_start", "date_end", "page", "limit"])
      if (q[k]) keep.set(k, q[k]!);
    redirect(`${tableHref(q.table)}${keep.size ? `?${keep}` : ""}`);
  }
  const tables = await ListMasterTables();
  if (tables.length === 0)
    return (
      <div className="flex h-40 items-center justify-center text-slate-500">
        You do not have access to any master data table.
      </div>
    );
  return (
    <AssetLayoutGrid label="Master data tables">
      <MasterCards tables={tables} />
    </AssetLayoutGrid>
  );
}
