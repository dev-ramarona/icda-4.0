import "server-only";
import { LibHasPermit, PermitUser } from "@/lib/permit";
import { getAccessToken, verifyAccessToken } from "@/lib/session";
import { redirect } from "next/navigation";
import { GetSummary, ListInfo } from "../../handlers/user";
import { infoType, queryUserType } from "../../models/model";
import UserCards from "./cards";
import { USER_TABS, UserTab } from "./tabs";

// Data bersama setiap halaman Users: token, tab yang boleh dibuka,
// ringkasan KPI, dan hak akses user (untuk kartu "Your access").
export async function userPage() {
  const token = await verifyAccessToken(await getAccessToken());
  const tabs = USER_TABS.filter((t) =>
    LibHasPermit(token.permitkey, PermitUser.view(t.sub)),
  ).map((t) => t.tab as UserTab);
  const [summary, info] = await Promise.all([
    tabs.length ? GetSummary() : Promise.resolve({}),
    ListInfo(),
  ]);
  return { token, tabs, summary, info };
}

// Halaman tab: akses dicek di server; tanpa izin -> kembali ke overview
export async function tabPage(tab: UserTab) {
  const page = await userPage();
  if (!page.tabs.includes(tab)) redirect("/private/user");
  const sub = USER_TABS.find((t) => t.tab === tab)!.sub;
  const can = (make: (sub: string) => string) =>
    LibHasPermit(page.token.permitkey, make(sub));
  return {
    ...page,
    canCreate: can(PermitUser.create),
    canUpdate: can(PermitUser.update),
    canDownload: can(PermitUser.download),
  };
}

// Query halaman (search, page, limit, issue) dari URL
export function userQuery(q: Record<string, string | undefined>) {
  return {
    search: q.search ?? "",
    page: Number(q.page) || 1,
    limit: Number(q.limit) || 10,
    issue: q.issue === "1" ? "1" : undefined,
  } satisfies queryUserType;
}

// Kartu pemilih halaman (server -> client)
export function UserPageCards({
  page,
}: {
  page: Awaited<ReturnType<typeof userPage>>;
}) {
  const { token, tabs, summary, info } = page;
  const rules = scopeRules(info);
  return (
    <section className="p-3">
      <UserCards
        summary={summary}
        tabs={tabs}
        access={{
          role: info.title || info.role || token.role,
          permits: token.permitkey.includes("SUPER")
            ? "All"
            : String(info.permits.length),
          formats: token.formatkey.includes("SUPER")
            ? "All"
            : String(info.formats.length),
          scope: rules ? `${rules} rule${rules > 1 ? "s" : ""}` : "All data",
        }}
      />
    </section>
  );
}

const scopeRules = (info: infoType) =>
  info.filters.filter((f) => f.field && f.field.toLowerCase() !== "all").length;
