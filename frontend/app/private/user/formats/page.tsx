import { ListFormats, ListMenus } from "../handlers/user";
import { tabPage, userQuery, UserPageCards } from "../ui/manage/server";
import FormatsView from "../ui/formats/view";

// /private/user/formats
export const metadata = { title: "Formats · Users & access" };

export default async function Page(props: {
  searchParams: Promise<Record<string, string | undefined>>;
}) {
  const querys = userQuery(await props.searchParams);
  const page = await tabPage("formats");
  // Pilihan untuk form hanya diambil kalau user bisa create / update
  const withForm = page.canCreate || page.canUpdate;
  const [list, menus] = await Promise.all([
    ListFormats(querys),
    withForm ? ListMenus() : Promise.resolve([]),
  ]);
  return (
    <>
      <UserPageCards page={page} />
      <FormatsView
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
