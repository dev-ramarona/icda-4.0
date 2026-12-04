import AssetHeader, { HeaderSub } from "@/assets/header";

// Modul Users: /private/user (overview) dan /private/user/<tab>
export const metadata = { title: "Users & access" };

// Judul & deskripsi tiap tab (/private/user/<tab>)
const PAGES: Record<string, HeaderSub> = {
  accounts: {
    title: "Accounts",
    desc: "Login accounts, their role and status",
  },
  roles: { title: "Roles", desc: "What each role can open, download and edit" },
  formats: {
    title: "Formats",
    desc: "Columns and row filters for detail and aggregate tables",
  },
  permits: {
    title: "Permits",
    desc: "Every action that can be granted to a role",
  },
  logs: {
    title: "Activity log",
    desc: "Who did what and when: logins, views, downloads and changes",
  },
};

export default function Layout({ children }: { children: React.ReactNode }) {
  return (
    <main className="min-h-fit pb-10">
      <AssetHeader
        icon="users"
        crumbs={[{ label: "Users & access" }]}
        title="Users & access"
        desc="Manage accounts, roles, data formats and permissions"
        subs={{ base: "/private/user", pages: PAGES }}
      />
      {children}
    </main>
  );
}
