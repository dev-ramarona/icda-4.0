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

// Ikon tiap tabel master (sub)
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
export const tableIcon = (sub: string) => ICONS[sub] ?? Database;

// Path halaman satu tabel: /private/master/<sub huruf kecil>
export const tableHref = (sub: string) =>
  `/private/master/${sub.toLowerCase()}`;
