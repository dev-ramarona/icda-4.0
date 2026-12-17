"use client";

// Insight Revenue (satu hari): untuk manajemen. Urutan mengikuti pertanyaan:
// hasil hari itu (kartu) -> rute yang perlu keputusan -> region/airline ->
// tren -> prime time. Pembanding kartu = rata-rata harian 30 hari
// sebelumnya. Kartu memakai AssetKpi.

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import AssetKpi from "@/assets/kpi";
import { AssetLayoutFix } from "@/assets/layout";
import {
  fmtInt,
  fmtPercent,
  fmtRupiah,
  statusBreakEven,
  statusByTarget,
  statusProfit,
  KPI_TARGET,
} from "@/lib/kpi";
import {
  ArrowRight,
  BadgeDollarSign,
  Gauge,
  Package,
  Plane,
  Receipt,
  Scale,
  Ticket,
  UsersRound,
  Wallet,
  Weight,
} from "lucide-react";
import { RevenueInsight, RevenueMetric } from "../../models/revenue";
import {
  airlineName,
  div,
  fmtDate,
  fmtDayLong,
  fmtDayMonth,
  fmtDec,
  fmtKg,
  fmtNum,
  fmtPct,
  fmtRp,
  isLoss,
  perDay,
  regionName,
  sumMetrics,
  ymdToDate,
} from "./lib";
import { useRevenueNav } from "./nav";
import { Composition } from "./parts";
import {
  AssetBarItem,
  ASSET_CHIP,
  AssetSegment,
  AssetTabbedList,
} from "@/assets/panel";
import { AssetFacts } from "@/assets/kpi";
import PrimeTime from "./prime";
import Trends from "./trends";

export default function Insight({
  data,
  airline,
  region,
  cargoHref,
}: {
  data: RevenueInsight;
  airline: string[];
  region: string[];
  // Link ke halaman Cargo (hanya kalau user punya akses)
  cargoHref?: string;
}) {
  const { go } = useRevenueNav();
  // Routes: Round trip (default) atau One way, disimpan di URL (rd=ow) tanpa
  // memuat ulang data (hanya hitungan ulang di layar)
  const params = useSearchParams();
  const oneWay = params.get("rd") === "ow";
  const setOneWay = (on: boolean) => {
    const search = new URLSearchParams(window.location.search);
    if (on) search.set("rd", "ow");
    else search.delete("rd");
    const query = search.toString();
    window.history.replaceState(
      null,
      "",
      query ? `${window.location.pathname}?${query}` : window.location.pathname,
    );
  };
  const s = data.summary;
  const hasBase = data.baseline_days > 0;
  const avg = hasBase ? perDay(data.baseline, data.baseline_days) : null;
  const D = ymdToDate(data.date);
  const baseline = `${data.baseline_days}-day avg`;

  const cancelRate = fmtPct(div(s.cancelled, s.flights + s.cancelled));

  // Konteks: tanggal + dasar pembanding sebagai chip, pengecualian sebagai catatan
  const header = (
    <div className="flex flex-col items-center gap-1.5">
      <div className="flex flex-wrap items-center justify-center gap-2 text-xs">
        <span className={`${ASSET_CHIP} font-semibold text-slate-800`}>
          {fmtDayLong(D)}
        </span>
        <span className={ASSET_CHIP}>
          {hasBase ? (
            <>
              vs daily average{" "}
              <b>
                {fmtDate(ymdToDate(data.baseline_from))} –{" "}
                {fmtDate(ymdToDate(data.baseline_to))}
              </b>{" "}
              ({data.baseline_days} days)
            </>
          ) : (
            "No earlier days to compare with yet"
          )}
        </span>
        {(s.flights > 0 || s.cancelled > 0) && (
          <span className={ASSET_CHIP}>
            <b>{fmtNum(s.flights)}</b> flown · <b>{fmtNum(s.cancelled)}</b>{" "}
            cancelled ({cancelRate})
          </span>
        )}
      </div>
      <p className="text-[0.6875rem] text-slate-500">
        Excluding OPENCI, cancelled and charter flights.
      </p>
    </div>
  );

  if (s.flights === 0 && s.cancelled === 0) {
    return (
      <div className="flex flex-col gap-3">
        {header}
        <AssetLayoutFix className="h-40 w-full">
          <div className="flex h-full flex-col items-center justify-center text-slate-500">
            <p className="font-semibold text-slate-600">No data</p>
            <p className="text-sm">No flights match this filter.</p>
          </div>
        </AssetLayoutFix>
      </div>
    );
  }

  const profit = (m: RevenueMetric) => m.revenue - m.cost;
  // Rasio dalam satuan persen (0-100) untuk kartu
  const pct = (a: number, b: number) => (b ? (a / b) * 100 : 0);
  const coverage = (m: RevenueMetric) => pct(m.revenue, m.cost);
  const lf = (m: RevenueMetric) => pct(m.passengers, m.seats);
  const rpp = (m: RevenueMetric) => div(m.revenue, m.passengers) ?? 0;
  const ppf = (m: RevenueMetric) => div(m.passengers, m.flights) ?? 0;
  const rph = (m: RevenueMetric) => div(m.revenue, m.hours) ?? 0;
  const cph = (m: RevenueMetric) => div(m.cost, m.hours) ?? 0;
  const prev = (f: (m: RevenueMetric) => number) => (avg ? f(avg) : undefined);

  // Sparkline: hari-hari baseline + hari dipilih, rentangnya ditulis di bawah
  // Hari yang data Join Flight-nya belum masuk tidak dipakai (tanggal dipilih tetap)
  const history = data.history.filter(
    (h) => h.joined !== false || Number(h.key) === data.date,
  );
  const days = history.filter(
    (h) => Number(h.key) >= data.baseline_from && Number(h.key) <= data.date,
  );
  const spark = (f: (m: RevenueMetric) => number) => days.map(f);
  const sparkRange: [string, string] | undefined =
    days.length > 1
      ? [fmtDayMonth(ymdToDate(Number(days[0].key))), fmtDayMonth(D)]
      : undefined;
  const hasCargo =
    s.cargo > 0 ||
    s.weight > 0 ||
    (avg?.cargo ?? 0) > 0 ||
    (avg?.weight ?? 0) > 0;
  const kpi = { baseline, sparkRange };

  // Region & airline: urut ticket revenue, grup tanpa revenue disembunyikan
  const bars = (
    rows: RevenueMetric[],
    name: (k: string) => string,
    active: string[],
  ): AssetBarItem[] =>
    rows
      .filter((r) => r.revenue > 0 && r.key)
      .sort((a, b) => b.revenue - a.revenue)
      .map((r) => ({
        key: String(r.key),
        label: name(String(r.key)),
        value: r.revenue,
        valueText: fmtRp(r.revenue),
        detail: `${fmtPercent(coverage(r))} of cost · LF ${fmtPercent(lf(r))}`,
        loss: isLoss(r),
        active: active.length === 1 && active[0] === r.key,
      }));
  const pick = (param: "rg" | "al", current: string[]) => (key: string) =>
    go({
      [param]: current.length === 1 && current[0] === key ? null : key,
      pg: null,
    });

  // Round trip: A-B + B-A = "A ⇄ B". One way: tiap arah sendiri "A → B".
  // Rute multi-leg tetap apa adanya.
  const pairs = new Map<
    string,
    { label: string; routes: string[]; rows: RevenueMetric[] }
  >();
  for (const r of data.routes) {
    if (!r.key) continue;
    const route = String(r.key);
    const parts = route.split("-");
    const label =
      parts.length !== 2
        ? route
        : oneWay
          ? parts.join(" → ")
          : [...parts].sort().join(" ⇄ ");
    const p = pairs.get(label) ?? { label, routes: [], rows: [] };
    p.routes.push(route);
    p.rows.push(r);
    pairs.set(label, p);
  }
  const pairList = [...pairs.values()]
    .map((p) => ({ ...p, m: sumMetrics(p.rows) }))
    .filter((p) => p.m.flights > 0 && p.m.revenue > 0)
    .map((p) => ({ ...p, margin: profit(p.m) }));
  // Batang = laba/rugi; per flight ditulis supaya rute ramai tidak menang sendiri
  const routeItems = (rows: typeof pairList): AssetBarItem[] =>
    rows.map((p) => ({
      key: p.routes.join(","),
      label: p.label,
      value: p.margin,
      valueText: `${p.margin > 0 ? "+" : ""}${fmtRp(p.margin)}`,
      detail: `${p.margin > 0 ? "+" : ""}${fmtRp(p.margin / p.m.flights)} / flight · ${fmtNum(p.m.flights)} flights · LF ${fmtPct(div(p.m.passengers, p.m.seats))} · ticket ${fmtRp(p.m.revenue)} vs cost ${fmtRp(p.m.cost)}`,
      loss: p.margin < 0,
      good: p.margin > 0,
    }));
  const best = routeItems(
    pairList.filter((p) => p.margin > 0).sort((a, b) => b.margin - a.margin),
  );
  const worst = routeItems(
    pairList.filter((p) => p.margin < 0).sort((a, b) => a.margin - b.margin),
  );
  const openRoute = (key: string) =>
    go(
      {
        sp: "day",
        gb: null,
        rt: key,
        q: null,
        st: null,
        so: null,
        dr: null,
        pg: null,
      },
      "aggregates",
    );
  const routeNote = oneWay
    ? "One way, each direction on its own. Select a route to see its flights"
    : "Round trip, both directions together. Select a route to see its flights";

  return (
    <div className="flex flex-col gap-3">
      {header}

      {/* Kartu: satu grid, 8 kartu = 2 baris x 4 di desktop, 4 x 2 di tablet */}
      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <AssetLayoutFix>
          <AssetKpi
            {...kpi}
            label="Ticket revenue"
            value={s.revenue}
            previous={avg?.revenue}
            format={fmtRupiah}
            spark={spark((m) => m.revenue)}
            icon={<BadgeDollarSign />}
            hint="NTA + YQ + YR of flown flights on the reporting date"
          >
            <Composition
              parts={[
                { label: "NTA", value: s.nta },
                { label: "YQ", value: s.yq },
                { label: "YR", value: s.yr },
              ]}
              format={fmtRupiah}
            />
          </AssetKpi>
        </AssetLayoutFix>
        <AssetLayoutFix>
          <AssetKpi
            {...kpi}
            label="Operating cost"
            value={s.cost}
            previous={prev((m) => m.cost)}
            format={fmtRupiah}
            neutral
            spark={spark((m) => m.cost)}
            icon={<Receipt />}
            hint="Cost/hr x flight hours. Neutral: more cost can simply mean more flights."
          >
            <AssetFacts
              rows={[
                ["Cost per flight hour", fmtRupiah(cph(s))],
                ["Flight hours", fmtDec(s.hours)],
              ]}
            />
          </AssetKpi>
        </AssetLayoutFix>
        <AssetLayoutFix>
          <AssetKpi
            {...kpi}
            label="Profit / loss"
            value={profit(s)}
            previous={prev(profit)}
            format={fmtRupiah}
            deltaKind="amount"
            status={statusProfit(profit(s))}
            statusLabel={profit(s) >= 0 ? "Profit" : "Loss"}
            loss={profit(s) < 0}
            spark={spark(profit)}
            icon={<Wallet />}
            hint="Ticket revenue minus operating cost"
          >
            <AssetFacts
              rows={[
                ["Per flight", fmtRupiah(div(profit(s), s.flights) ?? 0)],
                ["Per flight hour", fmtRupiah(rph(s) - cph(s))],
              ]}
            />
          </AssetKpi>
        </AssetLayoutFix>
        <AssetLayoutFix>
          <AssetKpi
            {...kpi}
            label="Ticket vs cost"
            value={coverage(s)}
            previous={prev(coverage)}
            format={fmtPercent}
            deltaKind="points"
            status={statusBreakEven(s.revenue, s.cost)}
            statusLabel={s.revenue >= s.cost ? "Covers cost" : "Below cost"}
            spark={spark(coverage)}
            icon={<Scale />}
            hint="Ticket revenue ÷ operating cost. Below 100% = ticket does not cover cost."
          >
            <AssetFacts
              rows={[
                ["Ticket per flight hour", fmtRupiah(rph(s))],
                ["Cost per flight hour", fmtRupiah(cph(s))],
              ]}
            />
          </AssetKpi>
        </AssetLayoutFix>
        <AssetLayoutFix>
          <AssetKpi
            {...kpi}
            label="Load factor"
            value={lf(s)}
            previous={prev(lf)}
            format={fmtPercent}
            deltaKind="points"
            status={statusByTarget(lf(s), KPI_TARGET.lf)}
            statusLabel={
              lf(s) >= KPI_TARGET.lf.good
                ? "On target"
                : lf(s) >= KPI_TARGET.lf.warning
                  ? "Near target"
                  : "Below target"
            }
            spark={spark(lf)}
            icon={<Gauge />}
            hint={`Passengers flown ÷ seats. Target >= ${KPI_TARGET.lf.good}%`}
          >
            <AssetFacts
              rows={[
                ["Passengers", fmtNum(s.passengers)],
                ["Seats", fmtNum(s.seats)],
              ]}
            />
          </AssetKpi>
        </AssetLayoutFix>
        <AssetLayoutFix>
          <AssetKpi
            {...kpi}
            label="Passengers per flight"
            value={ppf(s)}
            previous={prev(ppf)}
            format={(v) => fmtDec(v)}
            spark={spark(ppf)}
            icon={<UsersRound />}
            hint="Passengers flown ÷ flights flown"
          >
            <AssetFacts
              rows={[
                ["Total passengers", fmtNum(s.passengers)],
                ["Seats per flight", fmtDec(div(s.seats, s.flights))],
              ]}
            />
          </AssetKpi>
        </AssetLayoutFix>
        <AssetLayoutFix>
          <AssetKpi
            {...kpi}
            label="Ticket per passenger"
            value={rpp(s)}
            previous={prev(rpp)}
            format={fmtRupiah}
            spark={spark(rpp)}
            icon={<Ticket />}
            hint="Ticket revenue ÷ passengers flown"
          >
            <AssetFacts
              rows={[
                [
                  "Cost per passenger",
                  fmtRupiah(div(s.cost, s.passengers) ?? 0),
                ],
                [
                  "Profit per passenger",
                  fmtRupiah(div(profit(s), s.passengers) ?? 0),
                ],
              ]}
            />
          </AssetKpi>
        </AssetLayoutFix>
        <AssetLayoutFix>
          <AssetKpi
            {...kpi}
            label="Flights flown"
            value={s.flights}
            previous={prev((m) => m.flights)}
            format={fmtInt}
            neutral
            spark={spark((m) => m.flights)}
            icon={<Plane />}
            hint="Operating flights flown on the date. Neutral: more flights is not good or bad by itself."
          >
            <AssetFacts
              rows={[
                ["Cancelled", `${fmtNum(s.cancelled)} (${cancelRate})`],
                ["Hours per flight", fmtDec(div(s.hours, s.flights))],
              ]}
            />
          </AssetKpi>
        </AssetLayoutFix>
      </div>

      {/* Kargo: referensi, terbang di pesawat yang sama, tanpa cost sendiri */}
      {hasCargo && (
        <div className="flex flex-col gap-2">
          <div className="flex flex-wrap items-center justify-center gap-x-3 gap-y-1 text-xs">
            <p className="font-semibold text-slate-500">
              Cargo (separate from ticket revenue, never added to it)
            </p>
            {cargoHref && (
              <Link
                href={cargoHref}
                className="inline-flex items-center gap-1 rounded-lg bg-white px-2.5 py-1 font-semibold text-sky-800 ring-1 ring-slate-200 duration-200 hover:bg-slate-50"
              >
                Open cargo page
                <ArrowRight className="h-3.5 w-3.5" />
              </Link>
            )}
          </div>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <AssetLayoutFix>
              <AssetKpi
                {...kpi}
                label="Cargo revenue"
                value={s.cargo}
                previous={prev((m) => m.cargo)}
                format={fmtRupiah}
                spark={spark((m) => m.cargo)}
                icon={<Package />}
                hint="Cargo flies on the same aircraft and has no cost of its own."
              />
            </AssetLayoutFix>
            <AssetLayoutFix>
              <AssetKpi
                {...kpi}
                label="Chargeable weight"
                value={s.weight}
                previous={prev((m) => m.weight)}
                format={(v) => fmtKg(v)}
                spark={spark((m) => m.weight)}
                icon={<Weight />}
                hint="Chargeable weight (kg), the weight cargo is billed on"
              />
            </AssetLayoutFix>
          </div>
        </div>
      )}

      {/* Rute dan Region/Airline: 2 panel bertab, sama tinggi, tanpa lubang
          walau jumlah barisnya berbeda */}
      <div className="grid grid-cols-1 gap-3 lg:grid-cols-2">
        <AssetTabbedList
          title="Routes"
          note={routeNote}
          extra={
            <AssetSegment
              label="Route direction"
              value={oneWay ? "ow" : "rt"}
              options={[
                ["rt", "Round trip"],
                ["ow", "One way"],
              ]}
              onChange={(v) => setOneWay(v === "ow")}
            />
          }
          tabs={[
            {
              key: "loss",
              label: "Biggest loss",
              items: worst,
              onSelect: openRoute,
              empty: "No loss-making routes on this date",
            },
            {
              key: "profit",
              label: "Most profitable",
              items: best,
              onSelect: openRoute,
              empty: "No profitable routes on this date",
            },
          ]}
        />
        <AssetTabbedList
          title="Region & Airline"
          note="Select one to filter the page. Red: ticket below cost"
          tabs={[
            {
              key: "region",
              label: "Region",
              items: bars(data.regions, regionName, region),
              onSelect: pick("rg", region),
              empty: "No data",
            },
            {
              key: "airline",
              label: "Airline",
              items: bars(data.airlines, airlineName, airline),
              onSelect: pick("al", airline),
              empty: "No data",
            },
          ]}
        />
      </div>

      <Trends
        page="revenue"
        history={history}
        date={data.date}
        historyFrom={data.history_from}
      />

      <PrimeTime
        hours={data.hours}
        slots={data.slots}
        days={data.prime_days}
        weekdays={data.weekdays}
        from={data.prime_from}
        to={data.date}
      />
    </div>
  );
}
