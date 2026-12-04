import { ListLogs } from "../handlers/user";
import { queryLogType } from "../models/model";
import { tabPage, UserPageCards } from "../ui/manage/server";
import LogsView from "../ui/logs/view";

// Tanggal lokal server YYYY-MM-DD, mundur n hari
const day = (back = 0) => {
  const d = new Date();
  d.setDate(d.getDate() - back);
  return d.toLocaleDateString("en-CA");
};
// "ALL" dari pilihan = tanpa filter
const pick = (v?: string) => (v && v !== "ALL" ? v : "");

// /private/user/logs: activity log (read-only) + download CSV
export const metadata = { title: "Activity log · Users & access" };

export default async function Page(props: {
  searchParams: Promise<Record<string, string | undefined>>;
}) {
  const q = await props.searchParams;
  const page = await tabPage("logs");
  const issue = q.issue === "1" ? "1" : undefined;
  // Link "login gagal 7 hari" dari kartu: default 7 hari terakhir
  const start = q.date_start || day(issue ? 6 : 0);
  const querys: queryLogType = {
    search: q.search ?? "",
    page: Number(q.page) || 1,
    limit: Number(q.limit) || 25,
    date_start: start,
    date_end: q.date_end || (issue ? day() : start),
    username: q.username ?? "",
    action: pick(q.action),
    menu: pick(q.menu),
    issue,
  };
  const list = await ListLogs(querys);
  return (
    <>
      <UserPageCards page={page} />
      <LogsView
        rows={list.data}
        total={list.total}
        error={list.error}
        querys={querys}
        canDownload={page.canDownload}
      />
    </>
  );
}
