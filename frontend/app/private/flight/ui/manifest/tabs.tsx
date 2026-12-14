"use client";

// Pemilih tab kasus Manifest: berkelompok, deskripsi singkat, dan jumlah
// kasus "perlu dicek" di rentang tanggal & filter yang sedang dipakai.

import { AssetGroupPicker, PickerGroup, PickerItem } from "@/assets/picker";
import { useEffect, useState } from "react";
import { ActionManifestTabCounts } from "../../handlers/counts-action";
import { ManifestQuery } from "../../models/manifest";

const GROUPS: { label: string; keys: string[] }[] = [
  { label: "Summary", keys: ["OVERVIEW"] },
  {
    label: "Passengers & tickets",
    keys: ["TICKET", "INFANT", "PAPER", "CREW", "BOOKED", "WCHR"],
  },
  { label: "Baggage", keys: ["BAGGAGE", "SURCHARGE"] },
  { label: "Seats & routes", keys: ["SEATASSIGN", "IR", "JEDDAH"] },
  { label: "Data quality", keys: ["DATACHECK"] },
];

// Apa yang dihitung "to check" per tab (lihat tabCheckFields di backend)
const DESC: Record<string, string> = {
  OVERVIEW: "All passengers and every case at a glance",
  TICKET: "Flown without a ticket or coupon not USED",
  INFANT: "Infants aged 2+ or without an infant ticket",
  PAPER: "Paper tickets by office and agent",
  CREW: "Staff and non-revenue passengers",
  BOOKED: "Booked passengers who did not fly",
  WCHR: "Wheelchair requests by destination",
  BAGGAGE: "PNRs over the free allowance, not paid",
  SURCHARGE: "Suspect coupons for the surcharge check",
  SEATASSIGN: "Seat assignments that are not clear",
  IR: "Irregularity codes",
  JEDDAH: "Jeddah passengers without a tour code",
  DATACHECK: "Passenger data NOT CLEAR",
};

export default function ManifestTabPicker({
  tabs,
  value,
  query,
  pending,
  onChange,
}: {
  tabs: { key: string; title: string }[];
  value: string;
  query: ManifestQuery;
  pending: boolean;
  onChange: (key: string) => void;
}) {
  const [counts, countsSet] = useState<Record<string, number> | null>(null);
  const scope = `${query.ds}|${query.de}|${query.al}|${query.og}`;

  useEffect(() => {
    if (!query.ds) return;
    let live = true;
    ActionManifestTabCounts(query).then((c) => {
      if (live) countsSet(c);
    });
    return () => {
      live = false;
    };
    // scope mewakili tanggal + filter
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [scope]);

  const item = (t: { key: string; title: string }): PickerItem => {
    const n = counts?.[t.key];
    return {
      key: t.key,
      label: t.title,
      desc: DESC[t.key],
      count: counts === null ? (t.key === "OVERVIEW" ? undefined : null) : n,
      countLabel: "to check",
      tone: t.key === "DATACHECK" ? "alert" : "warn",
    };
  };
  const known = new Set(GROUPS.flatMap((g) => g.keys));
  const groups: PickerGroup[] = [
    ...GROUPS.map((g) => ({
      label: g.label,
      items: g.keys
        .map((k) => tabs.find((t) => t.key === k))
        .filter((t): t is { key: string; title: string } => !!t)
        .map(item),
    })),
    { label: "Other", items: tabs.filter((t) => !known.has(t.key)).map(item) },
  ];

  return (
    <AssetGroupPicker
      label="Manifest case"
      groups={groups}
      inlineMax={0}
      value={value}
      pending={pending}
      onChange={onChange}
    />
  );
}
