import { ListAccounts, ListKeyRoles } from "../handlers/user";
import { tabPage, userQuery, UserPageCards } from "../ui/manage/server";
import AccountsView from "../ui/accounts/view";

// /private/user/accounts
export const metadata = { title: "Accounts · Users & access" };

export default async function Page(props: {
  searchParams: Promise<Record<string, string | undefined>>;
}) {
  const querys = userQuery(await props.searchParams);
  const page = await tabPage("accounts");
  // Pilihan untuk form hanya diambil kalau user bisa create / update
  const withForm = page.canCreate || page.canUpdate;
  const [list, keyRoles] = await Promise.all([
    ListAccounts(querys),
    withForm ? ListKeyRoles() : Promise.resolve([]),
  ]);
  return (
    <>
      <UserPageCards page={page} />
      <AccountsView
        rows={list.data}
        total={list.total}
        error={list.error}
        querys={querys}
        canCreate={page.canCreate}
        canUpdate={page.canUpdate}
        canDownload={page.canDownload}
        keyRoles={keyRoles}
      />
    </>
  );
}
