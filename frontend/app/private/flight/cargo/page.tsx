import AssetHeader from "@/assets/header";
import { AssetLinkSegment } from "@/assets/segmented";
import AssetLayoutGrid from "@/assets/layout";
import { getAccessToken, verifyAccessToken } from "@/lib/session";
import {
  flightHome,
  LibHasPermit,
  PermitCargo,
  PermitFlight,
} from "@/lib/permit";
import { RevenueQuery } from "../models/revenue";
import { activeDate } from "../handlers/revenue";
import {
  cargoAggregateParams,
  GetCargoAggregates,
  GetCargoInsight,
  GetCargoOptions,
} from "../handlers/cargo";
import { RevenueNav, Dim } from "../ui/revenue/nav";
import FilterBar from "../ui/revenue/filterbar";
import { ErrorBox } from "../ui/revenue/error";
import { dateToIso } from "../ui/revenue/lib";
import CargoInsightView from "../ui/cargo/insight";
import CargoAggregates from "../ui/cargo/aggregates";
import PageSwitch, { flightPages } from "../ui/cargo/switch";

// Flight Data / Cargo (docs/flight/06-cargo.md): halaman sendiri, filter
// sama dengan Ticket revenue. Uang kargo tidak pernah digabung dengan uang
// tiket; berat (chargeable weight) sama penting dengan revenue.
export default async function Page(props: {
  searchParams: Promise<RevenueQuery>;
}) {
  const [accessToken, query] = await Promise.all([
    getAccessToken(),
    props.searchParams,
  ]);
  const token = await verifyAccessToken(accessToken);
  const can = (...keys: string[]) => LibHasPermit(token.permitkey, ...keys);
  const canInsight = can(PermitCargo.insight);
  const canAggregates = can(PermitCargo.aggregates);
  const pages = flightPages({
    ticket: can(
      PermitFlight.insight,
      PermitFlight.aggregates,
      PermitFlight.revenueDetail,
    ),
    manifest: can(PermitFlight.manifestDetail),
    cargo: canInsight || canAggregates,
  });

  const header = (
    <AssetHeader
      icon="plane"
      crumbs={[
        {
          label: "Flight data",
          // ke halaman pertama yang boleh dibuka (tanpa redirect server)
          href:
            flightHome(token.permitkey) === "/private/flight/cargo"
              ? undefined
              : flightHome(token.permitkey),
        },
        { label: "Cargo" },
      ]}
      title="Cargo"
      desc="Cargo revenue and chargeable weight per flight, separate from ticket revenue"
      right={<PageSwitch active="cargo" pages={pages} query={query} />}
    />
  );
  if (!canInsight && !canAggregates) {
    return (
      <main className="min-h-fit">
        {header}
        <p className="flex h-40 items-center justify-center text-slate-500">
          No access. Ask the admin for access to cargo data.
        </p>
      </main>
    );
  }

  const options = await GetCargoOptions();
  const opts = options.data;
  const date = opts && opts.max ? activeDate(query, opts) : null;
  const [insight, aggregates] = await Promise.all([
    canInsight && date ? GetCargoInsight(query, date) : null,
    canAggregates && date ? GetCargoAggregates(query, date) : null,
  ]);
  const list = (v?: string) => (v ? v.split(",").filter(Boolean) : []);
  const modules = [
    canInsight && ["insight", "Insight"],
    canAggregates && ["aggregates", "Aggregates"],
  ].filter(Boolean) as [string, string][];

  return (
    <main className="min-h-fit pb-10">
      {header}
      {date && modules.length > 1 && (
        <AssetLinkSegment
          ariaLabel="Sections"
          items={modules.map(([id, label]) => ({
            key: id,
            label,
            href: `#${id}`,
          }))}
        />
      )}

      {options.error && (
        <div className="p-3">
          <ErrorBox message={options.error} />
        </div>
      )}
      {opts && !opts.max && (
        <div className="flex h-40 flex-col items-center justify-center text-slate-500">
          <p className="font-semibold text-slate-600">No cargo data yet</p>
          <p className="text-sm">
            There is no cargo data matching your role&apos;s access.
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
                      No cargo matches this filter.
                    </div>
                  ) : (
                    <CargoInsightView
                      data={insight.data}
                      airline={list(query.al)}
                      region={list(query.rg)}
                    />
                  )}
                </AssetLayoutGrid>
              </div>
            )}
            {aggregates && (
              <div id="aggregates" className="scroll-mt-24">
                <AssetLayoutGrid label="Aggregates">
                  <CargoAggregates
                    data={aggregates.data}
                    error={aggregates.error}
                    query={query}
                    downloadParams={cargoAggregateParams(query, date)}
                    canDownload={can(PermitCargo.aggregatesDownload)}
                  />
                </AssetLayoutGrid>
              </div>
            )}
          </Dim>
        </RevenueNav>
      )}
    </main>
  );
}
