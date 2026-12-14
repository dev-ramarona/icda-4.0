import { Merge, PlaneTakeoff } from "lucide-react";
import Link from "next/link";

// Tombol pintas ke Master Join Flight / Charter dengan panel upload terbuka.
// Hanya untuk user yang boleh upload tabel itu (CREATE + UPDATE).
const ITEMS = {
  JOINFLIGHT: { label: "Join flight", icon: Merge },
  CHARTER: { label: "Charter", icon: PlaneTakeoff },
} as const;

export default function MasterShortcut({
  subs,
}: {
  subs: (keyof typeof ITEMS)[];
}) {
  if (subs.length === 0) return null;
  return (
    <div className="flex items-center gap-1.5">
      {subs.map((sub) => {
        const { label, icon: Icon } = ITEMS[sub];
        return (
          <Link
            key={sub}
            href={`/private/master/${sub.toLowerCase()}?upload=1`}
            title={`Open ${label} and upload a CSV`}
            className="inline-flex h-9 items-center gap-1.5 rounded-lg bg-white px-3 text-xs font-semibold whitespace-nowrap text-slate-700 ring-1 ring-slate-200 duration-200 hover:bg-slate-50"
          >
            <Icon className="h-4 w-4 text-sky-800" aria-hidden="true" />
            {label}
          </Link>
        );
      })}
    </div>
  );
}
