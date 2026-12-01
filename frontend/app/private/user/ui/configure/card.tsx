import { AssetLayoutFix } from "@/assets/layout";
import { FileSliders, KeyRound, ShieldCheck, UserRound } from "lucide-react";

// Sebelumnya kartu ini menampilkan angka dan tanggal dummy (123, 23, ...).
// Sekarang memakai jumlah data asli dari backend.
export default function CardConfigure({
  accounts,
  roles,
  formats,
  permits,
}: {
  accounts: number;
  roles: number;
  formats: number;
  permits: number;
}) {
  const items = [
    { title: "Total Account", amount: accounts, icon: UserRound },
    { title: "Total Role", amount: roles, icon: ShieldCheck },
    { title: "Total Format", amount: formats, icon: FileSliders },
    { title: "Total Permit", amount: permits, icon: KeyRound },
  ];
  return (
    <div className="grid grid-cols-2 justify-center gap-3 md:grid-cols-4">
      {items.map((item) => (
        <AssetLayoutFix key={item.title}>
          <div className="relative flex h-full min-h-20 flex-col justify-between p-1">
            <div className="absolute right-0 flex h-10 w-10 items-center justify-center rounded-xl bg-sky-200 text-sky-800 ring ring-white [&>svg]:h-5 [&>svg]:w-5">
              <item.icon />
            </div>
            <h3 className="text-sm font-semibold text-slate-500">
              {item.title}
            </h3>
            <p className="text-2xl font-semibold text-slate-900 tabular-nums">
              {new Intl.NumberFormat("id-ID").format(item.amount)}
            </p>
          </div>
        </AssetLayoutFix>
      ))}
    </div>
  );
}
