"use client";

// Semua perubahan filter halaman Revenue lewat sini: satu transition, jadi
// selama data baru dimuat, data lama tetap tampil (redup) dan tidak pernah
// tercampur dengan periode lain.

import { AssetLoading } from "@/assets/loading";
import { usePathname, useRouter } from "next/navigation";
import { createContext, useCallback, useContext, useTransition } from "react";

type Params = Record<string, string | null | undefined>;
type Nav = {
  pending: boolean;
  go: (params: Params, scrollTo?: string) => void;
};

const NavContext = createContext<Nav>({ pending: false, go: () => {} });

export function RevenueNav({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const path = usePathname();
  const [pending, start] = useTransition();

  const go = useCallback(
    (params: Params, scrollTo?: string) => {
      const search = new URLSearchParams(window.location.search);
      for (const [key, value] of Object.entries(params)) {
        if (value === null || value === undefined || value === "")
          search.delete(key);
        else search.set(key, value);
      }
      const query = search.toString();
      start(() => {
        router.replace(query ? `${path}?${query}` : path, { scroll: false });
      });
      if (scrollTo)
        document
          .getElementById(scrollTo)
          ?.scrollIntoView({ behavior: "smooth", block: "start" });
    },
    [router, path],
  );

  return (
    <NavContext.Provider value={{ pending, go }}>
      {children}
    </NavContext.Provider>
  );
}

export const useRevenueNav = () => useContext(NavContext);

// Bagian yang ikut redup saat data baru dimuat
export function Dim({ children }: { children: React.ReactNode }) {
  const { pending } = useRevenueNav();
  return (
    <>
      {/* Loader sama dengan halaman lain, di luar bagian yang diredupkan */}
      <AssetLoading show={pending} size="sm" />
      <div
        aria-busy={pending}
        className={`duration-200 ${pending ? "pointer-events-none opacity-50" : ""}`}
      >
        {children}
      </div>
    </>
  );
}
