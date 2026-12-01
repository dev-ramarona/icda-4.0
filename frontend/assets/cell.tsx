import { columnKind, formatCell, recordStatus } from "@/lib/kpi";
import { AssetStatus } from "./status";

// One table cell, formatted by its column (money, %, date, status, list)
export function AssetCell({ name, value }: { name: string; value: unknown }) {
  // Record status -> badge
  if (name === "status" && typeof value === "string") {
    const status = recordStatus(value);
    return status === "none" ? (
      <span>{value}</span>
    ) : (
      <AssetStatus status={status} label={value} size="xs" />
    );
  }

  // List of strings -> chips
  if (Array.isArray(value) && value.every((v) => typeof v !== "object")) {
    if (value.length === 0) return <span className="text-slate-400">-</span>;
    return (
      <div className="flex max-w-60 flex-wrap justify-center gap-1">
        {value.map((v, idx) => (
          <span
            key={idx}
            className="rounded-md bg-white px-1.5 py-0.5 text-[0.625rem] font-semibold whitespace-nowrap ring-1 ring-slate-200"
          >
            {String(v)}
          </span>
        ))}
      </div>
    );
  }

  const kind = columnKind(name);
  const numeric = !["text", "status"].includes(kind);
  return (
    <div
      className={`w-full max-w-60 wrap-break-word whitespace-normal ${
        numeric ? "text-right tabular-nums" : ""
      }`}
    >
      {formatCell(name, value)}
    </div>
  );
}
