import { memo, useMemo } from "react";
import {
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  LabelList,
  ResponsiveContainer,
  Tooltip,
  TooltipContentProps,
  XAxis,
  YAxis,
} from "recharts";
import { InsightTypeTopbot, queryFlightType } from "../../../models/model";
import {
  AssetLayoutScrolly,
  AssetLayoutTable,
  AssetLayoutTbodym,
  AssetLayoutTbodyl,
  AssetLayoutThead,
} from "@/assets/layout";
import AssetSegmented from "@/assets/segmented";
import { AssetCell } from "@/assets/cell";
import { AssetStatus } from "@/assets/status";
import {
  columnLabel,
  fmtCompact,
  formatCell,
  SERIES,
  GRADIENT,
  GRADIENT_CSS,
} from "@/lib/kpi";

type Row = InsightTypeTopbot & Record<string, number | string>;

export default function TopbotChartInsight({
  querys,
  dataInsight,
  byFlight,
  expanded,
}: {
  querys: queryFlightType;
  dataInsight: InsightTypeTopbot[];
  // true = satu route dipilih: baris berupa flight number (join), bukan route
  byFlight?: boolean;
  expanded: boolean;
}) {
  const unit = byFlight ? "flights" : "routes";
  const onRoute =
    byFlight && querys.route_insight ? ` on ${querys.route_insight}` : "";
  const suffix = querys.topbot_period === "daily" ? "daily" : "monthly";
  const isBottom = querys.topbot_rank === "bottom";
  const isRph = querys.topbot_value === "rph";
  const rows = dataInsight as Row[];

  // What the bar shows
  const bar = useMemo(() => {
    if (isRph) return `rph_${suffix}`;
    return `${isBottom ? "loss" : "profit"}_score_${suffix}`;
  }, [isRph, isBottom, suffix]);

  // Profit or loss amount per route in the period
  const result = (row: Row) =>
    Number(row[`profit_${suffix}`]) - Number(row[`loss_${suffix}`]);
  const isLoss = (row: Row) =>
    isRph
      ? Number(row[`rph_${suffix}`]) < Number(row[`cph_${suffix}`])
      : result(row) < 0;

  const lossCount = rows.filter(isLoss).length;
  const periodText =
    suffix === "daily"
      ? `on ${querys.insight_dot}`
      : `in the 30 days to ${querys.insight_dot}`;
  const tableKeys = [
    byFlight ? "flight_number_operating" : "route", // label kolom pertama
    `flight_${suffix}`,
    `lf_${suffix}`,
    `rph_${suffix}`,
    `cph_${suffix}`,
    `${isBottom ? "loss" : "profit"}_${suffix}`,
    `profit_prstnc_${suffix}`,
  ];

  return (
    <div className="flex h-full w-full flex-col items-center justify-center gap-3 overflow-hidden md:flex-row">
      <div
        className={`flex w-full flex-col items-start justify-center ${expanded ? "h-2/3 md:h-full" : "h-full"}`}
      >
        <div className="flex w-full flex-col items-center gap-y-2 pb-2 text-center text-slate-600 md:items-start md:text-left">
          <div>
            <div className="text-lg font-semibold">
              {isBottom
                ? `${byFlight ? "Flights" : "Routes"} needing attention${onRoute}`
                : `Best-performing ${unit}${onRoute}`}
            </div>
            <div className="text-xs text-slate-500">
              {isRph
                ? `Ranked by revenue per flight hour ${periodText}`
                : isBottom
                  ? `Ranked by loss score ${periodText}: loss amount x share of loss-making flights`
                  : `Ranked by profit score ${periodText}: profit amount x share of profitable flights`}
              {rows.length > 0 &&
                ` · ${lossCount} of ${rows.length} below cost`}
            </div>
          </div>
          <div className="flex flex-wrap justify-center gap-1.5 md:justify-start">
            <AssetSegmented
              queryKey="topbot_rank"
              value={isBottom ? "bottom" : "top"}
              ariaLabel="Rank"
              options={[
                { value: "top", label: "Best" },
                { value: "bottom", label: "Worst" },
              ]}
            />
            <AssetSegmented
              queryKey="topbot_period"
              value={suffix}
              ariaLabel="Period"
              options={[
                { value: "daily", label: "Day" },
                { value: "monthly", label: "30 days" },
              ]}
            />
            <AssetSegmented
              queryKey="topbot_value"
              value={isRph ? "rph" : "score"}
              ariaLabel="Measure"
              options={[
                { value: "score", label: "Score" },
                { value: "rph", label: "Revenue / hr" },
              ]}
            />
          </div>
        </div>

        {rows.length === 0 ? (
          <div className="flex h-full w-full items-center justify-center text-slate-500">
            No {unit} match this view.
          </div>
        ) : (
          <>
            <div className="flex gap-3 pb-1 text-xs text-slate-600">
              <span className="inline-flex items-center gap-1.5">
                <span
                  className="h-2.5 w-2.5 rounded-sm"
                  style={{ background: GRADIENT_CSS.high }}
                />
                Revenue covers cost
              </span>
              <span className="inline-flex items-center gap-1.5">
                <span
                  className="h-2.5 w-2.5 rounded-sm"
                  style={{ background: GRADIENT_CSS.low }}
                />
                Below cost
              </span>
            </div>
            <div className="h-full min-h-0 w-full">
              <Chartx data={rows} bar={bar} isLoss={isLoss} />
            </div>
          </>
        )}
      </div>

      {/* Table view */}
      <div
        className={`${expanded ? "h-1/3 w-full opacity-100 md:h-full md:w-1/2 md:p-3" : "h-0 w-0 opacity-0"} duration-300`}
      >
        <AssetLayoutScrolly className="h-full w-full p-3">
          <AssetLayoutTable>
            <AssetLayoutThead
              object={Object.fromEntries(
                [...tableKeys, "result"].map((k) => [k, ""]),
              )}
              stickyl={"active"}
            />
            <tbody>
              {rows.map((row) => (
                <tr key={row.route}>
                  {tableKeys.map((key, idx) =>
                    idx == 0 ? (
                      <AssetLayoutTbodyl key={key}>
                        {row.route}
                      </AssetLayoutTbodyl>
                    ) : (
                      <AssetLayoutTbodym key={key}>
                        <AssetCell name={key} value={row[key]} />
                      </AssetLayoutTbodym>
                    ),
                  )}
                  <AssetLayoutTbodym>
                    <AssetStatus
                      status={isLoss(row) ? "critical" : "good"}
                      label={isLoss(row) ? "Loss" : "Profit"}
                      size="xs"
                    />
                  </AssetLayoutTbodym>
                </tr>
              ))}
            </tbody>
          </AssetLayoutTable>
        </AssetLayoutScrolly>
      </div>
    </div>
  );
}

function RouteTooltip({ active, payload }: TooltipContentProps) {
  if (!active || !payload?.length) return null;
  const row = payload[0].payload as Row;
  const suffix = String(payload[0].dataKey).endsWith("_daily")
    ? "daily"
    : "monthly";
  const keys = [
    String(payload[0].dataKey),
    `flight_${suffix}`,
    `lf_${suffix}`,
    `rph_${suffix}`,
    `cph_${suffix}`,
  ];
  return (
    <div className="rounded-lg bg-white px-3 py-2 text-xs shadow-lg ring-1 ring-slate-200">
      <div className="pb-1 font-semibold text-slate-800">{row.route}</div>
      {keys.map((k, i) => (
        <div
          key={k}
          className={`flex justify-between gap-4 ${i === 0 ? "pb-1" : ""}`}
        >
          <span className="text-slate-500">{columnLabel(k)}</span>
          <span className="font-semibold text-slate-800 tabular-nums">
            {formatCell(k, row[k])}
          </span>
        </div>
      ))}
    </div>
  );
}

// Horizontal ranked bars, one color, red = below cost
const Chartx = memo(function Chartx({
  data,
  bar,
  isLoss,
}: {
  data: Row[];
  bar: string;
  isLoss: (row: Row) => boolean;
}) {
  return (
    <ResponsiveContainer width="100%" height="100%">
      <BarChart
        data={data}
        layout="vertical"
        margin={{ top: 0, right: 48, bottom: 0, left: 0 }}
      >
        {/* Gradasi asli chart (horizontal) */}
        <defs>
          <linearGradient id="toptenh" x1="1" y1="0" x2="0" y2="0">
            <stop offset="50%" stopColor={GRADIENT.highStart} />
            <stop offset="100%" stopColor={GRADIENT.highEnd} />
          </linearGradient>
          <linearGradient id="toptenl" x1="1" y1="0" x2="0" y2="0">
            <stop offset="50%" stopColor={GRADIENT.lowStart} />
            <stop offset="100%" stopColor={GRADIENT.lowEnd} />
          </linearGradient>
        </defs>
        <CartesianGrid stroke={SERIES.grid} horizontal={false} />
        <YAxis
          type="category"
          dataKey="route"
          interval={0}
          width="auto"
          tickLine={false}
          axisLine={false}
          tick={{ fill: "#52514e", fontSize: 10, fontWeight: 600 }}
        />
        <XAxis
          type="number"
          tickLine={false}
          axisLine={false}
          tick={{ fill: SERIES.axis, fontSize: 10 }}
          tickFormatter={(v) => fmtCompact(Number(v), 0)}
        />
        <Tooltip
          content={RouteTooltip}
          cursor={{ fill: "rgba(11,11,11,0.05)" }}
        />
        <Bar dataKey={bar} radius={[0, 4, 4, 0]} isAnimationActive={false}>
          {data.map((row) => (
            <Cell
              key={row.route}
              fill={isLoss(row) ? "url(#toptenl)" : "url(#toptenh)"}
            />
          ))}
          <LabelList
            dataKey={bar}
            position="right"
            fill="#52514e"
            fontSize={10}
            formatter={(d) => fmtCompact(Number(d))}
          />
        </Bar>
      </BarChart>
    </ResponsiveContainer>
  );
});
