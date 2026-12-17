import { redirect } from "next/navigation";
import { Suspense } from "react";
import AssetHeader from "@/assets/header";
import AssetLayoutGrid, { AssetSkeleton } from "@/assets/layout";
import { getAccessToken, verifyAccessToken } from "@/lib/session";
import {
  LibHasPermit,
  PermitCargo,
  PermitFlight,
  PermitMaster,
  handlesIssues,
} from "@/lib/permit";
import ErrorSummary from "./ui/issues/issues";
import MasterShortcut from "./ui/revenue/shortcut";
import { queryFlightType } from "./models/model";
import { RevenueQuery } from "./models/revenue";
import FetchDetail from "./ui/detail/fetch";
import {
  activeDate,
  joinPending,
  aggregateParams,
  GetRevenueAggregates,
  GetRevenueInsight,
  GetRevenueOptions,
} from "./handlers/revenue";
import { RevenueNav, Dim } from "./ui/revenue/nav";
import FilterBar from "./ui/revenue/filterbar";
import Insight from "./ui/revenue/insight";
import Aggregates from "./ui/revenue/aggregates";
import { ErrorBox } from "./ui/revenue/error";
import { JoinPendingNote } from "./ui/revenue/join";
import { dateToIso } from "./ui/revenue/lib";
import PageSwitch, { flightPages, pageHref } from "./ui/cargo/switch";

export const metadata = { title: "Revenue · Flight data" };

// Flight Data / Revenue (docs/flight): satu halaman, satu filter, dari
// ringkas (Insight) ke rinci (Aggregates, panel flight, detail penumpang).
export default async function Page(props: {
  searchParams: Promise<RevenueQuery & queryFlightType>;
}) {
  const [accessToken, query] = await Promise.all([
    getAccessToken(),
    props.searchParams,
  ]);
  const token = await verifyAccessToken(accessToken);
  const can = (...keys: string[]) => LibHasPermit(token.permitkey, ...keys);
  const canInsight = can(PermitFlight.insight);
  const canAggregates = can(PermitFlight.aggregates);
  const canCargo = can(PermitCargo.insight, PermitCargo.aggregates);
  // Detail di halaman ini hanya format revenue; manifest punya halaman sendiri
  const canDetail = can(PermitFlight.revenueDetail);
  const detailDownload = can(PermitFlight.revenueDetailDownload)
    ? ["REVENUE"]
    : [];
  const pages = flightPages({
    ticket: canInsight || canAggregates || canDetail,
    manifest: can(PermitFlight.manifestDetail),
    cargo: canCargo,
  });

  const header = (
    <AssetHeader
      icon="plane"
      crumbs={[{ label: "Flight data" }, { label: "Revenue" }]}
      title="Flight revenue"
      desc="Ticket results, costs and the routes that need a decision"
      right={
        <div className="flex flex-wrap items-center justify-center gap-2">
          <PageSwitch active="ticket" pages={pages} query={query} />
          {/* Pintas upload Join Flight / Charter (role yang boleh upload) */}
          <MasterShortcut
            subs={(["JOINFLIGHT", "CHARTER"] as const).filter((sub) =>
              PermitMaster.canUpload(token.permitkey, sub),
            )}
          />
        </div>
      }
    />
  );
  // Tanpa akses revenue: langsung ke halaman yang boleh dibuka
  if (!pages.includes("ticket")) {
    if (pages.includes("manifest")) redirect("/private/flight/manifest");
    if (pages.includes("cargo")) redirect("/private/flight/cargo");
  }
  if (!canInsight && !canAggregates && !canDetail) {
    return (
      <main className="min-h-fit">
        {header}
        <p className="flex h-40 items-center justify-center text-slate-500">
          No access. Ask the admin for access to flight data.
        </p>
      </main>
    );
  }

  return (
    <main className="min-h-fit pb-10">
      {header}

      {/* Tiap bagian dimuat sendiri: detail tidak menunggu chart */}
      {(canInsight || canAggregates) && (
        <Suspense
          fallback={
            <>
              {canInsight && <AssetSkeleton label="Insight" height="h-96" />}
              {canAggregates && <AssetSkeleton label="Aggregates" />}
            </>
          }
        >
          <RevenueCharts
            query={query}
            canInsight={canInsight}
            canAggregates={canAggregates}
            canCargo={canCargo}
            canDownload={can(PermitFlight.aggregatesDownload)}
            canJoinUpload={PermitMaster.canUpload(
              token.permitkey,
              "JOINFLIGHT",
            )}
          />
        </Suspense>
      )}

      {canDetail && (
        <section id="detail" className="scroll-mt-24">
          <Suspense fallback={<AssetSkeleton label="Passenger detail" />}>
            <FetchDetail
              querys={query as queryFlightType}
              sub="REVENUE"
              downloadSubs={detailDownload}
            />
          </Suspense>
        </section>
      )}
      {/* Ringkasan pending error proses (penanggung jawab error) */}
      {handlesIssues(token.permitkey) && <ErrorSummary page="SLSRPT" />}
    </main>
  );
}

// Options -> filter bar, insight dan aggregates (bagian paling lambat).
async function RevenueCharts({
  query,
  canInsight,
  canAggregates,
  canCargo,
  canDownload,
  canJoinUpload,
}: {
  query: RevenueQuery & queryFlightType;
  canInsight: boolean;
  canAggregates: boolean;
  canCargo: boolean;
  canDownload: boolean;
  canJoinUpload: boolean;
}) {
  const options = await GetRevenueOptions();
  const opts = options.data;
  const date = opts && opts.max ? activeDate(query, opts) : null;
  const [insight, aggregates] = await Promise.all([
    canInsight && date ? GetRevenueInsight(query, date) : null,
    canAggregates && date ? GetRevenueAggregates(query, date) : null,
  ]);
  const list = (v?: string) => (v ? v.split(",").filter(Boolean) : []);

  return (
    <>
      {options.error && (
        <div className="p-3">
          <ErrorBox message={options.error} />
        </div>
      )}
      {opts && !opts.max && (
        <div className="flex h-40 flex-col items-center justify-center text-slate-500">
          <p className="font-semibold text-slate-600">No flight data yet</p>
          <p className="text-sm">
            There is no data matching your role&apos;s access.
          </p>
        </div>
      )}

      {opts && date && (
        <RevenueNav>
          <FilterBar
            key={`${dateToIso(date)}|${query.al}|${query.rg}|${query.og}`}
            options={opts}
            date={dateToIso(date)}
            airline={query.al}
            region={query.rg}
            origin={query.og}
          />
          {joinPending(date, opts) && (
            <JoinPendingNote
              date={date}
              ready={opts.ready ?? 0}
              canUpload={canJoinUpload}
            />
          )}
          <Dim>
            {insight && (
              <div id="insight" className="scroll-mt-24">
                <AssetLayoutGrid label="Insight">
                  {insight.error || !insight.data ? (
                    <ErrorBox
                      message={insight.error ?? "Insight not available"}
                    />
                  ) : insight.data.empty ? (
                    <div className="flex h-40 items-center justify-center rounded-xl bg-slate-100 text-slate-500 ring ring-white">
                      No flights match this filter.
                    </div>
                  ) : (
                    <Insight
                      data={insight.data}
                      airline={list(query.al)}
                      region={list(query.rg)}
                      cargoHref={
                        canCargo ? pageHref("cargo", query) : undefined
                      }
                    />
                  )}
                </AssetLayoutGrid>
              </div>
            )}
            {aggregates && (
              <div id="aggregates" className="scroll-mt-24">
                <AssetLayoutGrid label="Aggregates">
                  <Aggregates
                    data={aggregates.data}
                    error={aggregates.error}
                    query={query}
                    downloadParams={aggregateParams(query, date)}
                    canDownload={canDownload}
                  />
                </AssetLayoutGrid>
              </div>
            )}
          </Dim>
        </RevenueNav>
      )}
    </>
  );
}
