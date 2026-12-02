import { SERIES } from "@/lib/kpi";
import { slotHours } from "@/lib/slot";

// Label sumbu X chart time bucket, dua baris: nama slot + rentang jam
export function AssetSlotTick({
  x,
  y,
  payload,
}: {
  x?: number | string;
  y?: number | string;
  payload?: { value: string };
}) {
  const slot = payload?.value ?? "";
  return (
    <text x={Number(x)} y={Number(y)} textAnchor="middle">
      <tspan
        x={Number(x)}
        dy="0.9em"
        fill="#52514e"
        fontSize={11}
        fontWeight={600}
      >
        {slot}
      </tspan>
      <tspan x={Number(x)} dy="1.3em" fill={SERIES.axis} fontSize={10}>
        {slotHours(slot)}
      </tspan>
    </text>
  );
}
