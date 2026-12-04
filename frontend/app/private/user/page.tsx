import { redirect } from "next/navigation";
import Access from "./ui/access/access";
import { userPage, UserPageCards } from "./ui/manage/server";
import { USER_TABS } from "./ui/manage/tabs";

// /private/user = overview: kartu pemilih halaman + "Your access".
// Link lama ?config=<tab> dialihkan ke /private/user/<tab>.
export default async function Page(props: {
  searchParams: Promise<Record<string, string | undefined>>;
}) {
  const q = await props.searchParams;
  if (q.config && USER_TABS.some((t) => t.tab === q.config)) {
    const keep = new URLSearchParams();
    for (const k of ["search", "page", "limit", "issue"])
      if (q[k]) keep.set(k, q[k]!);
    redirect(`/private/user/${q.config}${keep.size ? `?${keep}` : ""}`);
  }
  const page = await userPage();
  return (
    <>
      <UserPageCards page={page} />
      <Access
        userInfo={page.info}
        namefull={page.token.namefull}
        superPermit={page.token.permitkey.includes("SUPER")}
        superFormat={page.token.formatkey.includes("SUPER")}
      />
    </>
  );
}
