import {
  CircleAlert,
  CircleCheck,
  CircleMinus,
  TriangleAlert,
} from "lucide-react";
import { KpiStatus, STATUS_COLOR, STATUS_LABEL } from "@/lib/kpi";

const ICON = {
  good: CircleCheck,
  warning: TriangleAlert,
  critical: CircleAlert,
  none: CircleMinus,
};

// Status pill: icon + text, so meaning never depends on color alone
export function AssetStatus({
  status,
  label,
  size = "sm",
}: {
  status: KpiStatus;
  label?: string;
  size?: "xs" | "sm";
}) {
  const Icon = ICON[status];
  const text = label ?? STATUS_LABEL[status];
  if (!text) return null;
  return (
    <span
      className={`inline-flex items-center gap-1 rounded-full bg-white font-semibold whitespace-nowrap text-slate-700 ring-1 ring-slate-200 ${
        size === "xs" ? "px-1.5 py-0 text-[0.625rem]" : "px-2 py-0.5 text-xs"
      }`}
    >
      <Icon
        className={size === "xs" ? "h-3 w-3" : "h-3.5 w-3.5"}
        style={{ color: STATUS_COLOR[status] }}
        strokeWidth={2.5}
        aria-hidden="true"
      />
      {text}
    </span>
  );
}
