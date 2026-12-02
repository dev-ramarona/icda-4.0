// Slot waktu keberangkatan (time bucket). Harus sama dengan timeBucketExpr
// di backend (handler_flight_source.go) dan konversi kargo: Dawn 0-4, Morning 5-10, dst.
export const SLOT_ORDER = ["Dawn", "Morning", "Afternoon", "Evening", "Night"];

const SLOT_HOURS: Record<string, string> = {
  Dawn: "00:00–04:59",
  Morning: "05:00–10:59",
  Afternoon: "11:00–14:59",
  Evening: "15:00–18:59",
  Night: "19:00–23:59",
};

export const slotHours = (slot: string) => SLOT_HOURS[slot] ?? "";
