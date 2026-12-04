import { ListPermits, ListMenus } from "../handlers/user";
import { tabPage, userQuery, UserPageCards } from "../ui/manage/server";
import PermitsView from "../ui/permits/view";

// /private/user/permits
export const metadata = { title: "Permits · Users & access" };

export default async function Page(props: {
  searchParams: Promise<Record<string, string | undefined>>;
}) {
  const querys = userQuery(await props.searchParams);
  const page = await tabPage("permits");
  // Pilihan untuk form hanya diambil kalau user bisa create / update
  const withForm = page.canCreate || page.canUpdate;
  const [list, menus] = await Promise.all([
    ListPermits(querys),
    withForm ? ListMenus() : Promise.resolve([]),
  ]);
  return (
    <>
      <UserPageCards page={page} />
      <PermitsView
        rows={list.data}
        total={list.total}
        error={list.error}
        querys={querys}
        canCreate={page.canCreate}
        canUpdate={page.canUpdate}
        canDownload={page.canDownload}
        menus={menus}
      />
    </>
  );
}
