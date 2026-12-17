"use client";

// Filter bar Revenue / Cargo: komponen bersama flight (../filter/filterbar)
// dengan region, tanpa periode. Ganti filter = kembali ke halaman 1.

import FlightFilterBar from "../filter/filterbar";
import { RevenueOptions } from "../../models/revenue";
import { useRevenueNav } from "./nav";

export default function FilterBar({
  options,
  date,
  airline,
  region,
  origin,
}: {
  options: RevenueOptions;
  date: string;
  airline?: string;
  region?: string;
  origin?: string;
}) {
  const { pending, go } = useRevenueNav();
  return (
    <FlightFilterBar
      options={options}
      date={date}
      airline={airline}
      region={region}
      origin={origin}
      pending={pending}
      // Detail penumpang ikut filter ini: kembali ke halaman 1 juga
      onApply={(p) => go({ ...p, pg: null, page_detail: null })}
    />
  );
}
