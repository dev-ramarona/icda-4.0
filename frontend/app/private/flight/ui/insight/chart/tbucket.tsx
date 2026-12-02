import { memo } from "react";
import {
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  LabelList,
  ReferenceLine,
  ResponsiveContainer,
  Tooltip,
  TooltipContentProps,
  XAxis,
  YAxis,
} from "recharts";
import { InsightTypeTbucket, queryFlightType } from "../../../models/model";
import {
  AssetLayoutScrolly,
  AssetLayoutTable,
  AssetLayoutTbodyl,
  AssetLayoutTbodym,
  AssetLayoutThead,
} from "@/assets/layout";
import AssetSegmented from "@/assets/segmented";
import { AssetCell } from "@/assets/cell";
import { AssetSlotTick } from "@/assets/slottick";
import { slotHours } from "@/lib/slot";
import {
  columnLabel,
  fmtCompact,
  fmtPercent,
  formatCell,
  KPI_TARGET,
  SERIES,
  GRADIENT,
  GRADIENT_CSS,
  STATUS_COLOR,
  statusByTarget,
} from "@/lib/kpi";

type Row = InsightTypeTbucket & Record<string, number | string>;
type Measure = "lf" | "rph" | "profit";

export default function TbucketChartInsight({
  querys,
  dataInsight,
  expanded,
}: {
  querys: queryFlightType;
  dataInsight: InsightTypeTbucket[];
  expanded: boolean;
}) {
  const suffix = querys.tbucket_period === "daily" ? "daily" : "monthly";
  const measure: Measure = (["lf", "rph", "profit"] as const).includes(
    querys.tbucket_value as Measure,
  )
    ? (querys.tbucket_value as Measure)
    : "lf";
  const bar = `${measure}_${suffix}`;
  const rows = dataInsight as Row[];

  // Bar color carries status: below cost / loss / below LF target
  // Gradasi asli: biru = normal, merah-kuning = di bawah target / biaya / rugi
  const colorOf = (row: Row) => {
    const v = Number(row[bar]);
    const low =
      measure === "lf"
        ? statusByTarget(v, KPI_TARGET.lf) !== "good"
        : measure === "rph"
          ? v < Number(row[`cph_${suffix}`])
          : v < 0;
    return low ? "url(#tbucketl)" : "url(#tbucketh)";
  };

  // Weakest slot for the subtitle
  const weakest = rows.length
    ? rows.reduce((a, b) => (Number(b[bar]) < Number(a[bar]) ? b : a))
    : undefined;
  const periodText =
    suffix === "daily"
      ? `on ${querys.insight_dot}`
      : `in the 30 days to ${querys.insight_dot}`;
  const tableKeys = [
    "tbucket",
    `flight_${suffix}`,
    `lf_${suffix}`,
    `rph_${suffix}`,
    `cph_${suffix}`,
    `profit_${suffix}`,
    `profit_prstnc_${suffix}`,
  ];
  const legend =
    measure === "lf"
      ? [
          {
            color: GRADIENT_CSS.high,
            label: `On target (>= ${KPI_TARGET.lf.good}%)`,
          },
          {
            color: GRADIENT_CSS.low,
            label: `Below target (< ${KPI_TARGET.lf.good}%)`,
          },
        ]
      : [
          {
            color: GRADIENT_CSS.high,
            label: measure === "rph" ? "Revenue covers cost" : "Profit",
          },
          {
            color: GRADIENT_CSS.low,
            label: measure === "rph" ? "Below cost" : "Loss",
          },
        ];

  return (
    <div className="flex h-full w-full flex-col items-center justify-center gap-3 overflow-hidden md:flex-row">
      <div
        className={`flex w-full flex-col items-start justify-center ${expanded ? "h-2/3 md:h-full" : "h-full"}`}
      >
        <div className="flex w-full flex-col items-center gap-y-2 pb-2 text-center text-slate-600 md:items-start md:text-left">
          <div>
            <div className="text-lg font-semibold">
              Performance by time of day
            </div>
            <div className="text-xs text-slate-500">
              {columnLabel(bar)} per departure slot {periodText}
              {weakest &&
                ` · weakest: ${weakest.tbucket} (${formatCell(bar, weakest[bar])})`}
            </div>
          </div>
          <div className="flex flex-wrap justify-center gap-1.5 md:justify-start">
            <AssetSegmented
              queryKey="tbucket_value"
              value={measure}
              ariaLabel="Measure"
              options={[
                { value: "lf", label: "Load factor" },
                { value: "rph", label: "Revenue / hr" },
                { value: "profit", label: "Profit" },
              ]}
            />
            <AssetSegmented
              queryKey="tbucket_period"
              value={suffix}
              ariaLabel="Period"
              options={[
                { value: "daily", label: "Day" },
                { value: "monthly", label: "30 days" },
              ]}
            />
          </div>
        </div>

        {rows.length === 0 ? (
          <div className="flex h-full w-full items-center justify-center text-slate-500">
            No data for this view.
          </div>
        ) : (
          <>
            <div className="flex flex-wrap gap-x-3 gap-y-1 pb-1 text-xs text-slate-600">
              {legend.map((l) => (
                <span
                  key={l.label}
                  className="inline-flex items-center gap-1.5"
                >
                  <span
                    className="h-2.5 w-2.5 rounded-sm"
                    style={{ background: l.color }}
                  />
                  {l.label}
                </span>
              ))}
            </div>
            <div className="h-full min-h-0 w-full">
              <Chartx
                data={rows}
                bar={bar}
                measure={measure}
                colorOf={colorOf}
              />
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
              object={Object.fromEntries(tableKeys.map((k) => [k, ""]))}
              stickyl={"active"}
            />
            <tbody>
              {rows.map((row) => (
                <tr key={row.tbucket}>
                  {tableKeys.map((key, idx) =>
                    idx == 0 ? (
                      <AssetLayoutTbodyl key={key}>
                        {row.tbucket}
                        <span className="block text-[10px] font-normal text-slate-500">
                          {slotHours(row.tbucket)}
                        </span>
                      </AssetLayoutTbodyl>
                    ) : (
                      <AssetLayoutTbodym key={key}>
                        <AssetCell name={key} value={row[key]} />
                      </AssetLayoutTbodym>
                    ),
                  )}
                </tr>
              ))}
            </tbody>
          </AssetLayoutTable>
        </AssetLayoutScrolly>
      </div>
    </div>
  );
}

function SlotTooltip({ active, payload }: TooltipContentProps) {
  if (!active || !payload?.length) return null;
  const row = payload[0].payload as Row;
  const suffix = String(payload[0].dataKey).endsWith("_daily")
    ? "daily"
    : "monthly";
  const keys = [
    `flight_${suffix}`,
    `lf_${suffix}`,
    `rph_${suffix}`,
    `cph_${suffix}`,
    `profit_${suffix}`,
  ];
  return (
    <div className="rounded-lg bg-white px-3 py-2 text-xs shadow-lg ring-1 ring-slate-200">
      <div className="pb-1 font-semibold text-slate-800">
        {row.tbucket}
        <span className="pl-1.5 font-normal text-slate-500">
          {slotHours(row.tbucket)}
        </span>
      </div>
      {keys.map((k) => (
        <div key={k} className="flex justify-between gap-4">
          <span className="text-slate-500">{columnLabel(k)}</span>
          <span className="font-semibold text-slate-800 tabular-nums">
            {formatCell(k, row[k])}
          </span>
        </div>
      ))}
    </div>
  );
}

const Chartx = memo(function Chartx({
  data,
  bar,
  measure,
  colorOf,
}: {
  data: Row[];
  bar: string;
  measure: Measure;
  colorOf: (row: Row) => string;
}) {
  const isLf = measure === "lf";
  return (
    <ResponsiveContainer width="100%" height="100%">
      <BarChart
        data={data}
        margin={{ top: 16, right: 8, bottom: 0, left: 0 }}
        barCategoryGap="25%"
      >
        {/* Gradasi asli chart */}{" "}
        <defs>
          {" "}
          <linearGradient id="tbucketh" x1="0" y1="0" x2="0" y2="1">
            {" "}
            <stop offset="50%" stopColor={GRADIENT.highStart} />{" "}
            <stop offset="100%" stopColor={GRADIENT.highEnd} />{" "}
          </linearGradient>{" "}
          <linearGradient id="tbucketl" x1="0" y1="0" x2="0" y2="1">
            {" "}
            <stop offset="50%" stopColor={GRADIENT.lowStart} />{" "}
            <stop offset="100%" stopColor={GRADIENT.lowEnd} />{" "}
          </linearGradient>{" "}
        </defs>
        <CartesianGrid stroke={SERIES.grid} vertical={false} />
        <XAxis
          dataKey="tbucket"
          tickLine={false}
          axisLine={false}
          height={36}
          interval={0}
          tick={AssetSlotTick}
        />
        <YAxis
          width="auto"
          domain={isLf ? [0, 100] : undefined}
          tickLine={false}
          axisLine={false}
          tick={{ fill: SERIES.axis, fontSize: 10 }}
          tickFormatter={(v) => (isLf ? `${v}%` : fmtCompact(Number(v), 0))}
        />
        <Tooltip
          content={SlotTooltip}
          cursor={{ fill: "rgba(11,11,11,0.05)" }}
        />
        {isLf && (
          <ReferenceLine
            y={KPI_TARGET.lf.good}
            stroke={STATUS_COLOR.good}
            strokeDasharray="3 3"
          />
        )}
        <ReferenceLine y={0} stroke="#c3c2b7" />
        <Bar dataKey={bar} radius={[4, 4, 0, 0]} isAnimationActive={false}>
          {data.map((row) => (
            <Cell key={row.tbucket} fill={colorOf(row)} />
          ))}
          <LabelList
            dataKey={bar}
            position="top"
            fill="#52514e"
            fontSize={10}
            formatter={(d) =>
              isLf ? fmtPercent(Number(d)) : fmtCompact(Number(d))
            }
          />
        </Bar>
      </BarChart>
    </ResponsiveContainer>
  );
});
