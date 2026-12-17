"use client";

// Insight Cargo (satu hari). Uang kargo dan berat kargo sama penting, dan
// uang kargo tidak pernah digabung dengan uang tiket. Flights, passengers
// dan LF hanya pembanding (dari data flight dengan filter yang sama).
// Pembanding kartu = rata-rata harian 30 hari sebelumnya (sama dengan Revenue).

import { useState } from "react";
import AssetKpi from "@/assets/kpi";
import { AssetLayoutFix } from "@/assets/layout";
import { fmtRupiah } from "@/lib/kpi";
import { BadgeDollarSign, Coins, Weight } from "lucide-react";
import { CargoInsight, RevenueMetric } from "../../models/revenue";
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
  perDay,
  regionName,
  ymdToDate,
} from "../revenue/lib";
import { useRevenueNav } from "../revenue/nav";
import {
  AssetBarItem,
  ASSET_CHIP,
  AssetSegment,
  AssetTabbedList,
} from "@/assets/panel";
import { AssetFacts } from "@/assets/kpi";
import Trends from "../revenue/trends";
import { CARGO_METRICS } from "../revenue/metrics";

type Rank = "revenue" | "weight";

export default function CargoInsightView({
  data,
  airline,
  region,
}: {
  data: CargoInsight;
  airline: string[];
  region: string[];
}) {
  const { go } = useRevenueNav();
  const [rank, setRank] = useState<Rank>("revenue");
  const s = data.summary;
  const hasBase = data.baseline_days > 0;
  const avg = hasBase ? perDay(data.baseline, data.baseline_days) : null;
  const D = ymdToDate(data.date);
  const baseline = `${data.baseline_days}-day avg`;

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
        <span className={ASSET_CHIP}>
          <b>{fmtNum(s.cargo_flights)}</b> flights with cargo of{" "}
          <b>{fmtNum(s.flights)}</b> flown
        </span>
      </div>
      <p className="text-[0.6875rem] text-slate-500">
        Cargo revenue is separate from ticket revenue and never added to it.
        Excluding charter flights.
      </p>
    </div>
  );

  if (s.cargo === 0 && s.weight === 0) {
    return (
      <div className="flex flex-col gap-3">
        {header}
        <AssetLayoutFix className="h-40 w-full">
          <div className="flex h-full flex-col items-center justify-center text-slate-500">
            <p className="font-semibold text-slate-600">No cargo</p>
            <p className="text-sm">No cargo matches this filter.</p>
          </div>
        </AssetLayoutFix>
      </div>
    );
  }

  const prev = (f: (m: RevenueMetric) => number) => (avg ? f(avg) : undefined);
  const yieldKg = (m: RevenueMetric) => div(m.cargo, m.weight) ?? 0;

  // Sparkline: hari-hari baseline + hari dipilih, rentang ditulis di bawah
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
  const kpi = { baseline, sparkRange };

  // Daftar berperingkat: revenue atau berat; detail selalu menampilkan
  // keduanya + yield/kg, jumlah flight berkargo dan porsi dari total
  const rankOf = (m: RevenueMetric) =>
    rank === "revenue" ? m.cargo : m.weight;
  const listOf = (
    rows: RevenueMetric[],
    name: (k: string) => string,
    active: string[] = [],
  ): AssetBarItem[] =>
    rows
      .filter((r) => r.key && (r.cargo > 0 || r.weight > 0))
      .sort((a, b) => rankOf(b) - rankOf(a))
      .map((r) => ({
        key: String(r.key),
        label: name(String(r.key)),
        value: rankOf(r),
        valueText: rank === "revenue" ? fmtRp(r.cargo) : fmtKg(r.weight),
        detail: [
          rank === "revenue" ? fmtKg(r.weight) : fmtRp(r.cargo),
          `${fmtRp(div(r.cargo, r.weight))} / kg`,
          `${fmtNum(r.cargo_flights)} flights`,
          `${fmtPct(div(rankOf(r), rankOf(s)))} of total`,
        ].join(" · "),
        active: active.length === 1 && active[0] === r.key,
      }));

  const pick = (param: "rg" | "al", current: string[]) => (key: string) =>
    go({
      [param]: current.length === 1 && current[0] === key ? null : key,
      pg: null,
    });
  const openRoute = (route: string) =>
    go(
      { sp: "day", gb: null, rt: route, q: null, so: null, dr: null, pg: null },
      "aggregates",
    );

  return (
    <div className="flex flex-col gap-3">
      {header}

      {/* Kartu: uang & berat kargo berdampingan */}
      <div className="grid grid-cols-1 gap-3 md:grid-cols-3">
        <AssetLayoutFix>
          <AssetKpi
            {...kpi}
            label="Cargo revenue"
            value={s.cargo}
            previous={avg?.cargo}
            format={fmtRupiah}
            spark={spark((m) => m.cargo)}
            icon={<BadgeDollarSign />}
            hint="Revenue of all air waybills on flown flights. Separate from ticket revenue."
          >
            <AssetFacts
              rows={[
                [
                  "Flights with cargo",
                  `${fmtNum(s.cargo_flights)} of ${fmtNum(s.flights)}`,
                ],
                ["AWB", fmtNum(s.awb)],
              ]}
            />
          </AssetKpi>
        </AssetLayoutFix>
        <AssetLayoutFix>
          <AssetKpi
            {...kpi}
            label="Chargeable weight"
            value={s.weight}
            previous={avg?.weight}
            format={(v) => fmtKg(v)}
            spark={spark((m) => m.weight)}
            icon={<Weight />}
            hint="Chargeable weight (kg), the weight cargo is billed on"
          >
            <AssetFacts
              rows={[
                ["Kg per flight", fmtKg(div(s.weight, s.flights))],
                ["Pieces", fmtNum(s.pieces)],
              ]}
            />
          </AssetKpi>
        </AssetLayoutFix>
        <AssetLayoutFix>
          <AssetKpi
            {...kpi}
            label="Yield per kg"
            value={yieldKg(s)}
            previous={prev(yieldKg)}
            format={fmtRupiah}
            spark={spark(yieldKg)}
            icon={<Coins />}
            hint="Cargo revenue ÷ chargeable weight"
          >
            <AssetFacts
              rows={[
                ["Kg per AWB", fmtDec(div(s.weight, s.awb))],
                ["Revenue per AWB", fmtRp(div(s.cargo, s.awb))],
              ]}
            />
          </AssetKpi>
        </AssetLayoutFix>
      </div>

      {/* Urutan daftar: satu pilihan untuk kedua panel */}
      <div className="flex flex-wrap items-center justify-center gap-2 text-xs text-slate-500">
        <span className="font-semibold">Rank lists by</span>
        <AssetSegment
          label="Rank lists by"
          value={rank}
          options={[
            ["revenue", "Revenue"],
            ["weight", "Weight"],
          ]}
          onChange={(v) => setRank(v as Rank)}
        />
      </div>
      <div className="grid grid-cols-1 gap-3 lg:grid-cols-2">
        <AssetTabbedList
          title="Routes"
          note="Each direction on its own. Select a route to see its flights"
          tabs={[
            {
              key: "routes",
              label: "Top routes",
              items: listOf(data.routes, (k) => k),
              onSelect: openRoute,
              empty: "No cargo routes on this date",
            },
          ]}
        />
        <AssetTabbedList
          title="Region & Airline"
          note="Select one to filter the page"
          tabs={[
            {
              key: "region",
              label: "Region",
              items: listOf(data.regions, regionName, region),
              onSelect: pick("rg", region),
              empty: "No data",
            },
            {
              key: "airline",
              label: "Airline",
              items: listOf(data.airlines, airlineName, airline),
              onSelect: pick("al", airline),
              empty: "No data",
            },
          ]}
        />
      </div>

      <Trends
        page="cargo"
        history={history}
        date={data.date}
        historyFrom={data.history_from}
        metrics={CARGO_METRICS}
        defaults={["cargo", "weight"]}
      />
    </div>
  );
}
