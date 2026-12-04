"use client";

// Kartu pemilih halaman modul Users: "Your access" (overview) + satu kartu
// per tab yang boleh dilihat, berisi KPI kesehatan akses. Link "perlu
// perhatian" membuka tab dengan filter ?issue=1.

import { AssetPageCard, AssetPageCards } from "@/assets/pagecards";
import { ArrowRight, UserCheck } from "lucide-react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { userSummariesType, userSummaryType } from "../../models/model";
import { USER_TABS, UserTab } from "./tabs";

const fmt = (v?: number) => new Intl.NumberFormat("en-US").format(v ?? 0);
const statusRow = (s: userSummaryType): [string, string] => [
  "Active · passive · inactive",
  `${fmt(s.active)} · ${fmt(s.passive)} · ${fmt(s.inactive)}`,
];
const topMenu = (s: userSummaryType): [string, string] => [
  "Top menu",
  s.top_menu ? `${s.top_menu} (${fmt(s.top_menu_count)})` : "-",
];
const FACTS: Record<UserTab, (s: userSummaryType) => [string, string][]> = {
  accounts: (s) => [statusRow(s), ["New in last 30 days", fmt(s.new_30d)]],
  roles: (s) => [
    statusRow(s),
    [
      "Permits per role (avg)",
      new Intl.NumberFormat("en-US", { maximumFractionDigits: 1 }).format(
        s.avg_permits ?? 0,
      ),
    ],
  ],
  formats: (s) => [statusRow(s), topMenu(s)],
  permits: (s) => [statusRow(s), topMenu(s)],
  logs: (s) => [
    ["Actions today", fmt(s.today)],
    ["Failed logins (7 days)", fmt(s.failed_7d)],
  ],
};

export default function UserCards({
  summary,
  tabs,
  access,
}: {
  summary: userSummariesType;
  tabs: UserTab[];
  access: { role: string; permits: string; formats: string; scope: string };
}) {
  const issueOn = useSearchParams().get("issue") === "1";
  const cards: AssetPageCard[] = [
    {
      href: "/private/user",
      exact: true,
      title: "Your access",
      icon: UserCheck,
      value: access.role,
      facts: [
        ["Permits · formats", `${access.permits} · ${access.formats}`],
        ["Data scope", access.scope],
      ],
    },
    ...USER_TABS.filter((t) => tabs.includes(t.tab)).map((t) => {
      const s = summary[t.sub];
      const href = `/private/user/${t.tab}`;
      return {
        href,
        title: t.title,
        icon: t.icon,
        value: s ? fmt(s.total) : "-",
        status: s
          ? s.issues
            ? { status: "warning" as const, label: `${fmt(s.issues)} to check` }
            : { status: "good" as const, label: "All good" }
          : undefined,
        facts: s ? FACTS[t.tab](s) : undefined,
        footer: s ? (
          s.issues > 0 ? (
            <Link
              href={`${href}?issue=1`}
              className={`flex w-full items-center justify-between gap-2 rounded-lg px-2 py-1.5 text-xs font-semibold duration-200 ${
                issueOn
                  ? "bg-amber-100 text-amber-900"
                  : "bg-amber-50 text-amber-800 hover:bg-amber-100"
              }`}
            >
              <span>
                <span className="sm:hidden">Review {fmt(s.issues)}</span>
                <span className="hidden sm:inline">
                  {fmt(s.issues)} {t.issue}
                </span>
              </span>
              <ArrowRight className="h-3.5 w-3.5 shrink-0" />
            </Link>
          ) : (
            <p className="px-2 py-1.5 text-xs text-slate-400">
              Nothing to check
            </p>
          )
        ) : undefined,
      };
    }),
  ];
  return <AssetPageCards cards={cards} lead />;
}
