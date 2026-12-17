"use client";

// Bar yang menempel di atas saat scroll (tepat di bawah pil header h-7).
// Saat menempel di mobile, sisi kiri diberi ruang untuk tombol logo navbar
// (z-50, pojok kiri atas) supaya isi bar tidak tertindih. Di desktop konten
// sudah bergeser (md:px-28 di layout), jadi tidak perlu.
// z-35: di atas semua isi halaman (termasuk dropdown & loader section z-30)
// supaya tidak tertimpa saat scroll; di bawah pil header (40) & navbar (50).

import { ReactNode, useEffect, useRef, useState } from "react";

const TOP = 28; // = top-7

export function AssetStickyBar({
  children,
  className = "",
}: {
  children: ReactNode;
  className?: string;
}) {
  const ref = useRef<HTMLDivElement>(null);
  const [stuck, stuckSet] = useState(false);
  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const check = () => stuckSet(el.getBoundingClientRect().top <= TOP + 1);
    check();
    window.addEventListener("scroll", check, { passive: true });
    window.addEventListener("resize", check);
    return () => {
      window.removeEventListener("scroll", check);
      window.removeEventListener("resize", check);
    };
  }, []);
  return (
    <div
      ref={ref}
      className={`sticky top-7 z-35 pt-1 pr-3 transition-[padding] duration-300 ${stuck ? "pl-16 md:pl-3" : "pl-3"} ${className}`}
    >
      {children}
    </div>
  );
}
