"use client";

import AssetButton from "@/assets/button";
import { RotateCcw } from "lucide-react";
import { useRouter } from "next/navigation";
import { useTransition } from "react";

// Pesan error backend + tombol Retry (gaya kotak kosong halaman lain)
export function ErrorBox({ message }: { message: string }) {
  const router = useRouter();
  const [pending, start] = useTransition();
  return (
    <div
      role="alert"
      className="flex min-h-40 flex-col items-center justify-center gap-2 rounded-xl bg-slate-100 p-3 text-center ring ring-white"
    >
      <span className="text-sm font-semibold text-[#d03b3b]">{message}</span>
      <AssetButton
        className="h-8 w-24"
        color="dark"
        active="pasive"
        type="button"
        disabled={pending}
        action={() => start(() => router.refresh())}
      >
        <span className="flex items-center gap-1 text-xs">
          <RotateCcw className="h-3.5 w-3.5" />
          {pending ? "Retrying" : "Retry"}
        </span>
      </AssetButton>
    </div>
  );
}
