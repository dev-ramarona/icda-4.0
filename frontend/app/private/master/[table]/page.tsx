import { redirect } from "next/navigation";
import {
  ListMasterData,
  ListMasterMissing,
  ListMasterTables,
} from "../handlers/master";
import { masterFormType } from "../models/model";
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
// dialihkan ke daftar tabel.
// Dari Pending errors: ?eq_<field>=<nilai>&open=1&from=errors&ep=<jenis error>
//   eq_*  tabel hanya baris dengan key itu
//   open  form langsung terbuka: Edit kalau barisnya ada, Create (terisi
//         key-nya) kalau belum ada
// blank=1 = hanya baris yang perlu dilengkapi (mis. region kosong)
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
  const eq: Record<string, string> = {};
  for (const f of table.fields) {
    const v = q[`eq_${f.key}`]?.trim().toUpperCase();
    if (f.is_key && v) eq[f.key] = v;
  }
  const querys = {
    search: q.search ?? "",
    date_start: q.date_start ?? "",
    date_end: q.date_end ?? "",
    page: Number(q.page) || 1,
    limit: Number(q.limit) || 20,
    blank: table.blank && q.blank === "1" ? "1" : "",
    eq,
  };
  const [res, missing] = await Promise.all([
    ListMasterData(table.sub, querys),
    table.missing ? ListMasterMissing(table.sub) : null,
  ]);

  // Form yang langsung terbuka (link dari Pending errors / Missing from master)
  let openForm: masterFormType | undefined;
  if (q.open === "1" && Object.keys(eq).length > 0) {
    if (res.data.length === 1 && table.can_update)
      openForm = { row: res.data[0], create: false, nonce: 1 };
    else if (res.data.length === 0 && table.can_create)
      openForm = { row: { ...eq }, create: true, nonce: 1 };
  }
  const fromErrors = q.from === "errors";

  return (
    <MasterView
      // Key berganti tiap baris tujuan berganti: form dibuka lagi untuk baris itu
      key={JSON.stringify(eq)}
      openForm={openForm}
      blankTotal={res.blank}
      missing={missing}
      backToErrors={
        fromErrors
          ? `/private/process/psglst?d=all${/^[a-z]{2,10}$/.test(q.ep ?? "") ? `&ep=${q.ep}` : ""}`
          : undefined
      }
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
