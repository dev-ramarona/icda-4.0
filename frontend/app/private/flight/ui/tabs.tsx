import Link from "next/link";
import { PlaneTakeoff, Package } from "lucide-react";

// Pindah antara data penumpang (/flight) dan kargo (/flight/cargo).
// Hanya tampil kalau user punya akses ke keduanya.
export default function FlightTabs({
  active,
}: {
  active: "passenger" | "cargo";
}) {
  const tabs = [
    {
      key: "passenger",
      href: "/private/flight",
      label: "Passenger",
      icon: PlaneTakeoff,
    },
    {
      key: "cargo",
      href: "/private/flight/cargo",
      label: "Cargo",
      icon: Package,
    },
  ] as const;
  return (
    <nav className="flex justify-center px-3" aria-label="Flight data">
      <div className="flex gap-0.5 rounded-lg bg-white p-0.5 ring-1 ring-slate-200">
        {tabs.map(({ key, href, label, icon: Icon }) => (
          <Link
            key={key}
            href={href}
            aria-current={active === key ? "page" : undefined}
            className={`flex items-center gap-1.5 rounded-md px-4 py-1.5 text-sm font-semibold duration-200 ${
              active === key
                ? "bg-sky-800 text-white"
                : "text-slate-600 hover:bg-slate-100"
            }`}
          >
            <Icon className="h-4 w-4" strokeWidth={2.5} />
            {label}
          </Link>
        ))}
      </div>
    </nav>
  );
}
