"use client";

import { AssetPageCards } from "@/assets/pagecards";
import { masterTableType } from "../models/model";
import { tableHref, tableIcon } from "./tables";

// Overview /private/master: satu kartu per tabel yang boleh dilihat
export default function MasterCards({ tables }: { tables: masterTableType[] }) {
  return (
    <AssetPageCards
      cards={tables.map((t) => ({
        href: tableHref(t.sub),
        title: t.title,
        icon: tableIcon(t.sub),
        note: t.description,
        status: t.read_only
          ? { status: "none", label: "Read only" }
          : t.can_create || t.can_update
            ? { status: "good", label: "Editable" }
            : { status: "none", label: "View only" },
      }))}
    />
  );
}
