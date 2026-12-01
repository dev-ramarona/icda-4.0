"use client";

import AssetLayoutGrid from "@/assets/layout";
import AssetPagination from "@/assets/pagination";
import Switch, { modelSwitch } from "@/assets/switch";
import {
  Armchair,
  Banknote,
  CalendarDays,
  Clock,
  Coins,
  Database,
  Hash,
  Layers,
  Luggage,
  LucideIcon,
  Map,
  Merge,
  PlaneTakeoff,
  Receipt,
  Ruler,
  Tag,
  Timer,
} from "lucide-react";
import { AnimatePresence, motion } from "motion/react";
import { useState } from "react";
import {
  masterFormType,
  masterRowType,
  masterTableType,
  queryMasterType,
} from "../models/model";
import FormMaster from "./form";
import SearchMaster from "./search";
import TableMaster from "./table";

const ICONS: Record<string, LucideIcon> = {
  MILEAGE: Ruler,
  BLOCKTIME: Timer,
  CHARTER: PlaneTakeoff,
  JOINFLIGHT: Merge,
  FAREBASE: Tag,
  TAXES: Receipt,
  REGION: Map,
  SEATASSIGN: Armchair,
  FLIGHTLIST: CalendarDays,
  FLIGHTHOUR: Clock,
  FLIGHTNUMBER: Hash,
  CURRENCY: Coins,
  CLASSLEVEL: Layers,
  FREEBAGGAGE: Luggage,
  COSTPERHOUR: Banknote,
};

export default function Master({
  tables,
  table,
  rows,
  total,
  error,
  querys,
}: {
  tables: masterTableType[];
  table: masterTableType;
  rows: masterRowType[];
  total: number;
  error?: string;
  querys: queryMasterType;
}) {
  const [form, formSet] = useState<masterFormType>();

  const tabs: modelSwitch[] = tables.map((t) => ({
    title: t.title,
    link: t.sub,
    icon: ICONS[t.sub] ?? Database,
  }));

  return (
    <AssetLayoutGrid label="Master data management">
      <Switch params={tabs} nowParams={table.sub} query="table" />

      <div className="text-center text-sm text-slate-500">
        {table.description}
        {table.read_only && " Read only."}
      </div>

      <FormMaster table={table} actionData={form} actionSet={formSet} />

      <SearchMaster
        key={table.sub}
        table={table}
        querys={querys}
        onCreate={
          table.can_create
            ? () => formSet({ row: {}, create: true, nonce: Date.now() })
            : undefined
        }
      />

      <AnimatePresence mode="wait">
        <motion.div
          key={table.sub + (querys.page || 1)}
          initial={{ opacity: 0, x: 20 }}
          animate={{ opacity: 1, x: 0 }}
          exit={{ opacity: 0, x: -20 }}
          transition={{ duration: 0.2 }}
        >
          <TableMaster
            fields={table.fields}
            rows={rows}
            emptyText={error || "No data found. Try changing the search."}
            onEdit={
              table.can_update
                ? (row) => formSet({ row, create: false, nonce: Date.now() })
                : undefined
            }
          />
        </motion.div>
      </AnimatePresence>

      <AssetPagination
        currentPage={Number(querys.page) || 1}
        limit={Number(querys.limit) || 20}
        total={total}
        queryKey="page"
      />
    </AssetLayoutGrid>
  );
}
