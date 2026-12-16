import { redirect } from "next/navigation";
import { Suspense } from "react";
import { AssetSkeleton } from "@/assets/layout";
import AssetHeader from "@/assets/header";
import { getAccessToken, verifyAccessToken } from "@/lib/session";
import {
  flightHome,
  LibHasPermit,
  PermitCargo,
  PermitFlight,
  handlesIssues,
} from "@/lib/permit";
import ErrorSummary from "../ui/issues/issues";
import { queryFlightType } from "../models/model";
import { ManifestQuery } from "../models/manifest";
import { GetManifestInsight, GetManifestOptions } from "../handlers/manifest";
import FetchDetail from "../ui/detail/fetch";
import ManifestView from "../ui/manifest/view";
import PageSwitch, { flightPages } from "../ui/cargo/switch";
import { dateToIso, isoToDate } from "../ui/revenue/lib";
import { periodOf, periodRange, ymdOrNull } from "../ui/manifest/period";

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
        {
          label: "Flight data",
          // ke halaman pertama yang boleh dibuka (tanpa redirect server)
          href:
            flightHome(token.permitkey) === "/private/flight/manifest"
              ? undefined
              : flightHome(token.permitkey),
        },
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

  return (
    <main className="min-h-fit pb-10">
      {header}
      {/* Tiap bagian dimuat sendiri: detail tidak menunggu insight */}
      <Suspense fallback={<AssetSkeleton label="Insight" height="h-96" />}>
        <ManifestInsight
          query={query}
          canDownload={can(PermitFlight.manifestDetailDownload)}
          canReview={can(PermitFlight.manifestCheckReview)}
          canSubmit={can(PermitFlight.manifestCheckSubmit)}
        />
      </Suspense>
      <section id="detail" className="scroll-mt-24">
        <Suspense fallback={<AssetSkeleton label="Passenger detail" />}>
          <FetchDetail
            querys={query as queryFlightType}
            sub="MANIFEST"
            downloadSubs={
              can(PermitFlight.manifestDetailDownload) ? ["MANIFEST"] : []
            }
          />
        </Suspense>
      </section>
      {/* Ringkasan pending error proses (penanggung jawab error) */}
      {handlesIssues(token.permitkey) && <ErrorSummary page="MNFEST" />}
    </main>
  );
}

// Options -> tab, periode dan insight per kasus (bagian paling lambat).
async function ManifestInsight({
  query,
  canDownload,
  canReview,
  canSubmit,
}: {
  query: ManifestQuery & queryFlightType;
  canDownload: boolean;
  canReview: boolean;
  canSubmit: boolean;
}) {
  const options = await GetManifestOptions();
  const opts = options.data;
  const tabs = opts?.tabs ?? [];
  const tab = tabs.find((t) => t.key === query.tab) ?? tabs[0];

  // Satu tanggal (default: data terakhir) + periode (default per tab)
  let insight: Awaited<ReturnType<typeof GetManifestInsight>> | null = null;
  let full: Required<ManifestQuery> | null = null;
  if (tab && opts) {
    const last = ymdOrNull(opts.last_date) ?? new Date();
    const first = ymdOrNull(opts.first_date) ?? last;
    const picked = query.d ? isoToDate(query.d) : null;
    const end = picked && picked <= last && picked >= first ? picked : last;
    const pd = periodOf(tab.key, query.pd, tab.default_days);
    const [start] = periodRange(pd, end, first);
    full = {
      tab: tab.key,
      d: dateToIso(end),
      pd,
      ds: dateToIso(start),
      de: dateToIso(end),
      al: query.al ?? "",
      og: query.og ?? "",
    };
    insight = await GetManifestInsight(full);
  }

  return (
    <>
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
          airlines={opts.airlines ?? []}
          departures={opts.departures ?? []}
          canDownload={canDownload}
          canReview={canReview}
          canSubmit={canSubmit}
        />
      )}
    </>
  );
}
