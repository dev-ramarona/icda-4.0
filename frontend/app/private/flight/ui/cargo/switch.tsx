import { AssetLinkSegment } from "@/assets/segmented";
import { RevenueQuery } from "../../models/revenue";

export type FlightPage = "ticket" | "manifest" | "cargo";

// Pindah halaman Revenue <-> Cargo dengan tanggal & filter yang sama.
// Manifest memakai rentang tanggal sendiri, jadi hanya airline & origin.
export function pageHref(page: FlightPage, query: RevenueQuery) {
  const keep = new URLSearchParams();
  const keys =
    page === "manifest"
      ? (["al", "og"] as const)
      : (["d", "al", "rg", "og"] as const);
  for (const k of keys) {
    const v = query[k];
    if (v) keep.set(k, v);
  }
  const qs = keep.toString() ? `?${keep}` : "";
  const base = {
    ticket: "/private/flight",
    manifest: "/private/flight/manifest",
    cargo: "/private/flight/cargo",
  };
  return `${base[page]}${qs}`;
}

const LABEL: Record<FlightPage, string> = {
  ticket: "Revenue",
  manifest: "Manifest",
  cargo: "Cargo",
};

// Tombol pindah halaman Flight data: hanya halaman yang boleh dibuka user.
// Tidak tampil kalau user hanya punya satu halaman.
export default function PageSwitch({
  active,
  pages,
  query,
}: {
  active: FlightPage;
  pages: FlightPage[];
  query: RevenueQuery;
}) {
  if (pages.length < 2) return null;
  return (
    <AssetLinkSegment
      ariaLabel="Flight data pages"
      active={active}
      items={(["ticket", "manifest", "cargo"] as const)
        .filter((p) => pages.includes(p))
        .map((p) => ({ key: p, label: LABEL[p], href: pageHref(p, query) }))}
    />
  );
}

// Halaman Flight data yang boleh dibuka dari daftar permit
export function flightPages(can: {
  ticket: boolean;
  manifest: boolean;
  cargo: boolean;
}): FlightPage[] {
  return (["ticket", "manifest", "cargo"] as const).filter((p) => can[p]);
}
