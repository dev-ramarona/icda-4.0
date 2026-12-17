"use client";

// Pemilih format Detail: berkelompok (perlu diperbaiki / Revenue / Manifest),
// deskripsi singkat dan jumlah baris di rentang tanggal yang dipilih.

import { AssetGroupPicker, PickerGroup } from "@/assets/picker";
import { useEffect, useState } from "react";
import { ActionDetailFormatCounts } from "../../handlers/counts-action";
import { detailFormatType } from "../../models/model";

// Deskripsi per nama format (segmen terakhir key)
const DESC: Record<string, string> = {
  ALL: "Every passenger, all columns",
  TICKET: "Ticket and coupon status",
  BAGGAGE: "Checked baggage per PNR",
  SURCHARGE: "Baggage above the free allowance",
  INFANT: "Infant passengers",
  WCHR: "Wheelchair requests",
  PAPER: "Paper tickets",
  IR: "Irregularity codes",
  SEATASSIGN: "Seat assignment",
  CREW: "Staff and non-revenue",
  PALL: "Booked vs flown",
  JEDDAH: "Passengers routed via Jeddah",
  THAILION: "Thai Lion region",
  OVERPAX: "Per flight and cabin: cabin count, seats, highest check-in number",
};
const errorDesc = (sub: string) =>
  `${sub === "REVENUE" ? "Sales report" : "Manifest"} NOT CLEAR, download, fix and upload`;
const nameOf = (key: string) => key.slice(key.lastIndexOf(":") + 1);
const subName = (sub: string) => sub.charAt(0) + sub.slice(1).toLowerCase();

export default function DetailFormatPicker({
  formats,
  value,
  dateStart,
  dateEnd,
  page,
  pending,
  onChange,
}: {
  formats: detailFormatType[];
  value: string;
  dateStart: string;
  dateEnd: string;
  page: Record<string, string | undefined>; // filter bar halaman
  pending: boolean;
  onChange: (key: string) => void;
}) {
  const [counts, countsSet] = useState<Record<string, number> | null>(null);
  const subs = [...new Set(formats.map((f) => f.sub))];
  const range = `${dateStart}|${dateEnd}|${subs.join(",")}|${Object.values(page).join("|")}`;

  // Jumlah baris dimuat di belakang (tidak menahan tabel)
  useEffect(() => {
    if (!dateStart) return;
    let live = true;
    Promise.all(
      subs.map((s) =>
        ActionDetailFormatCounts(s, dateStart, dateEnd || dateStart, page),
      ),
    ).then((all) => {
      if (live) countsSet(Object.assign({}, ...all));
    });
    return () => {
      live = false;
    };
    // range mewakili dateStart, dateEnd, subs
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [range]);

  const item = (f: detailFormatType) => {
    const name = nameOf(f.key);
    const isError = name === "ERROR";
    return {
      key: f.key,
      label: f.title,
      desc: isError ? errorDesc(f.sub) : (DESC[name] ?? f.description),
      count: counts ? (counts[f.key] ?? undefined) : null,
      countLabel: isError ? "to fix" : "rows",
      tone: isError ? ("alert" as const) : ("plain" as const),
    };
  };
  const errors = formats.filter((f) => nameOf(f.key) === "ERROR");
  const groups: PickerGroup[] = [
    { label: "Needs fixing", items: errors.map(item) },
    ...subs.map((s) => ({
      label: `${subName(s)} formats`,
      items: formats
        .filter((f) => f.sub === s && nameOf(f.key) !== "ERROR")
        .map(item),
    })),
  ];

  return (
    <AssetGroupPicker
      label="Detail format"
      groups={groups}
      // Selalu dropdown: Revenue (3 format) dan Manifest (13) tampil sama
      inlineMax={0}
      value={value}
      pending={pending}
      onChange={onChange}
    />
  );
}
