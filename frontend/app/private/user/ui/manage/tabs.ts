import {
  FileSliders,
  History,
  KeyRound,
  ShieldCheck,
  UserRound,
} from "lucide-react";

// Halaman tab modul Users (path /private/user/<tab>) + sub permit USER
export type UserTab = "accounts" | "roles" | "formats" | "permits" | "logs";

export const USER_TABS = [
  {
    tab: "accounts",
    sub: "ACCOUNT",
    title: "Accounts",
    single: "account",
    icon: UserRound,
    issue: "role missing or inactive",
    placeholder: "Search by username, name, email, role or status...",
  },
  {
    tab: "roles",
    sub: "ROLE",
    title: "Roles",
    single: "role",
    icon: ShieldCheck,
    issue: "not used by any account, or without permits",
    placeholder: "Search by role key, title, description or status...",
  },
  {
    tab: "formats",
    sub: "FORMAT",
    title: "Formats",
    single: "format",
    icon: FileSliders,
    issue: "not used by any role",
    placeholder: "Search by format key, title, menu, sub or status...",
  },
  {
    tab: "permits",
    sub: "PERMIT",
    title: "Permits",
    single: "permit",
    icon: KeyRound,
    issue: "not assigned to any role",
    placeholder:
      "Search by permit key, title, menu, sub, endpoint or status...",
  },
  {
    tab: "logs",
    sub: "LOG",
    title: "Activity log",
    single: "log",
    icon: History,
    issue: "failed logins in last 7 days",
    placeholder: "Search by username, role, sub, target, path or IP...",
  },
] as const satisfies readonly {
  tab: UserTab;
  sub: string;
  title: string;
  single: string;
  icon: unknown;
  issue: string;
  placeholder: string;
}[];
