// Periode Manifest: satu tanggal (akhir) + periode -> rentang ds..de.
// Dipakai page (server) dan filter bar (client).

import { addDays, fmtDate, ymdToDate } from "../revenue/lib";
import type { FlightPeriod } from "../filter/filterbar";

export const PERIODS: FlightPeriod[] = [
  { key: "day", label: "Day", title: "Only the selected date" },
  { key: "7d", label: "7 days", title: "7 days up to the selected date" },
  { key: "30d", label: "30 days", title: "30 days up to the selected date" },
  {
    key: "month",
    label: "Month",
    title: "Calendar month of the selected date",
  },
  {
    key: "all",
    label: "All",
    title: "All data up to the selected date (e.g. cases still not clear)",
  },
];

// Overview membaca data penumpang mentah: tanpa "All" (maks 31 hari)
export const periodsFor = (tab: string) =>
  tab === "OVERVIEW" ? PERIODS.filter((p) => p.key !== "all") : PERIODS;

export function periodOf(
  tab: string,
  pd: string | undefined,
  defaultDays: number,
) {
  if (pd && periodsFor(tab).some((p) => p.key === pd)) return pd;
  return defaultDays >= 30 ? "30d" : "7d";
}

// Rentang tanggal [awal, akhir], tidak sebelum data pertama
export function periodRange(pd: string, end: Date, first: Date): [Date, Date] {
  let start: Date;
  switch (pd) {
    case "day":
      start = end;
      break;
    case "30d":
      start = addDays(end, -29);
      break;
    case "month":
      start = new Date(Date.UTC(end.getUTCFullYear(), end.getUTCMonth(), 1));
      break;
    case "all":
      start = first;
      break;
    default:
      start = addDays(end, -6);
  }
  return [start < first ? first : start, end];
}

export function fmtPeriod(start: Date, end: Date) {
  return start.getTime() === end.getTime()
    ? fmtDate(end)
    : `${fmtDate(start)} – ${fmtDate(end)}`;
}

export const ymdOrNull = (v: number) => (v ? ymdToDate(v) : null);
