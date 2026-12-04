import { ListRoles, ListKeyFormats, ListKeyPermits } from "../handlers/user";
import { tabPage, userQuery, UserPageCards } from "../ui/manage/server";
import RolesView from "../ui/roles/view";

// /private/user/roles
export const metadata = { title: "Roles · Users & access" };

export default async function Page(props: {
  searchParams: Promise<Record<string, string | undefined>>;
}) {
  const querys = userQuery(await props.searchParams);
  const page = await tabPage("roles");
  // Pilihan untuk form hanya diambil kalau user bisa create / update
  const withForm = page.canCreate || page.canUpdate;
  const [list, keyFormats, keyPermits] = await Promise.all([
    ListRoles(querys),
    withForm ? ListKeyFormats() : Promise.resolve([]),
    withForm ? ListKeyPermits() : Promise.resolve([]),
  ]);
  return (
    <>
      <UserPageCards page={page} />
      <RolesView
        rows={list.data}
        total={list.total}
        error={list.error}
        querys={querys}
        canCreate={page.canCreate}
        canUpdate={page.canUpdate}
        canDownload={page.canDownload}
        keyFormats={keyFormats}
        keyPermits={keyPermits}
      />
    </>
  );
}
