import { redirect } from "next/navigation";
import AssetHeader from "@/assets/header";
import { getAccessToken, verifyAccessToken } from "@/lib/session";
import { LibHasPermit, PermitCargo, PermitFlight } from "@/lib/permit";
import { queryFlightType } from "../models/model";
import { ManifestQuery } from "../models/manifest";
import { GetManifestInsight, GetManifestOptions } from "../handlers/manifest";
import FetchDetail from "../ui/detail/fetch";
import ManifestView from "../ui/manifest/view";
import PageSwitch, { flightPages } from "../ui/cargo/switch";
import { addDays, dateToIso, isoToDate, ymdToDate } from "../ui/revenue/lib";

export const metadata = { title: "Manifest · Flight data" };

// Flight Data / Manifest (docs/flight/07-manifest-cases.md): insight per
// kasus sesuai format role (infant, paper, bagasi & EBT, ...) + detail
// penumpang manifest. Tanpa uang dan tanpa baseline.
export default async function Page(props: {
  searchParams: Promise<ManifestQuery & queryFlightType>;
}) {
  const [accessToken, query] = await Promise.all([
    getAccessToken(),
    props.searchParams,
  ]);
  const token = await verifyAccessToken(accessToken);
  const can = (...keys: string[]) => LibHasPermit(token.permitkey, ...keys);
  const canManifest = can(PermitFlight.manifestDetail);
  const pages = flightPages({
    ticket: can(
      PermitFlight.insight,
      PermitFlight.aggregates,
      PermitFlight.revenueDetail,
    ),
    manifest: canManifest,
    cargo: can(PermitCargo.insight, PermitCargo.aggregates),
  });
  if (!canManifest) {
    if (pages.includes("ticket")) redirect("/private/flight");
    if (pages.includes("cargo")) redirect("/private/flight/cargo");
  }

  const header = (
    <AssetHeader
      icon="plane"
      crumbs={[
        { label: "Flight data", href: "/private/flight" },
        { label: "Manifest" },
      ]}
      title="Manifest"
      desc="Passenger cases to check: infants, paper tickets, baggage and more"
      right={
        <PageSwitch
          active="manifest"
          pages={pages}
          query={{ al: query.al, og: query.og }}
        />
      }
    />
  );
  if (!canManifest) {
    return (
      <main className="min-h-fit">
        {header}
        <p className="flex h-40 items-center justify-center text-slate-500">
          No access. Ask the admin for access to manifest data.
        </p>
      </main>
    );
  }

  const options = await GetManifestOptions();
  const opts = options.data;
  const tabs = opts?.tabs ?? [];
  const tab = tabs.find((t) => t.key === query.tab) ?? tabs[0];

  // Rentang default: N hari terakhir yang ada data detailnya (per tab)
  let insight: Awaited<ReturnType<typeof GetManifestInsight>> | null = null;
  let full: Required<ManifestQuery> | null = null;
  if (tab && opts) {
    const last = opts.last_date ? ymdToDate(opts.last_date) : new Date();
    const end = (query.de && isoToDate(query.de)) || last;
    const start =
      (query.ds && isoToDate(query.ds)) ||
      addDays(end, -(tab.default_days - 1));
    full = {
      tab: tab.key,
      ds: dateToIso(start),
      de: dateToIso(end),
      al: query.al ?? "",
      og: query.og ?? "",
    };
    insight = await GetManifestInsight(full);
  }

  return (
    <main className="min-h-fit pb-10">
      {header}
      {options.error && (
        <p className="flex h-20 items-center justify-center text-red-700">
          {options.error}
        </p>
      )}
      {opts && full && insight && (
        <ManifestView
          tabs={tabs}
          query={full}
          data={insight.data}
          error={insight.error}
          firstDate={opts.first_date}
          lastDate={opts.last_date}
          canDownload={can(PermitFlight.manifestDetailDownload)}
          canReview={can(PermitFlight.manifestCheckReview)}
          canSubmit={can(PermitFlight.manifestCheckSubmit)}
        />
      )}
      <section id="detail" className="scroll-mt-24">
        <FetchDetail
          querys={query as queryFlightType}
          sub="MANIFEST"
          downloadSubs={
            can(PermitFlight.manifestDetailDownload) ? ["MANIFEST"] : []
          }
        />
      </section>
    </main>
  );
}
