import AssetHeader, { HeaderSub } from "@/assets/header";
import { ListMasterTables } from "./handlers/master";

// Modul Master: /private/master (daftar tabel) dan /private/master/<tabel>
export const metadata = { title: "Master data" };

// Judul & deskripsi tiap tabel untuk header sub halaman (/private/master/<sub>)
const noDot = (s: string) => s.replace(/.s*$/, "");

export default async function Layout({
  children,
}: {
  children: React.ReactNode;
}) {
  const tables = await ListMasterTables();
  const pages: Record<string, HeaderSub> = {};
  for (const t of tables)
    pages[t.sub.toLowerCase()] = {
      title: t.title,
      desc: noDot(t.description || "Master data table"),
    };
  return (
    <main className="min-h-fit pb-10">
      <AssetHeader
        icon="database"
        crumbs={[{ label: "Master data" }]}
        title="Master data"
        desc="Reference data used to process flight, fare and tax records"
        subs={{ base: "/private/master", pages }}
      />
      {children}
    </main>
  );
}
