import { AssetSectionLoader } from "./loading";
// Layout scroolable
export function AssetLayoutFix({
  children,
  className,
}: {
  children: React.ReactNode;
  className?: string;
}) {
  return (
    <div
      className={`rounded-xl bg-slate-100 p-3 ring ring-white ${className ?? "h-full w-full"}`}
    >
      <div className="relative h-full w-full rounded-xl">{children}</div>
    </div>
  );
}

// Layout scroolable
export function AssetLayoutScrolly({
  children,
  className,
}: {
  children: React.ReactNode;
  className?: string;
}) {
  return (
    <div
      className={`w-full rounded-xl bg-slate-100 ring ring-white ${className ? className : "h-full p-1"}`}
    >
      <div className="relative z-10 h-full w-full overflow-auto rounded-xl">
        {children}
      </div>
    </div>
  );
}

// Kotak toolbar / filter: tampilan sama dengan AssetLayoutScrolly tapi TANPA
// overflow, supaya dropdown & popover di dalamnya tidak terpotong.
export function AssetLayoutBar({
  children,
  className = "",
}: {
  children: React.ReactNode;
  className?: string;
}) {
  return (
    <div
      className={`relative z-10 h-fit w-full rounded-xl bg-slate-100 p-1 ring ring-white ${className}`}
    >
      {children}
    </div>
  );
}

// Layout grid
export default function AssetLayoutGrid({
  children,
  label,
}: {
  children: React.ReactNode;
  label: string;
}) {
  return (
    <section className="p-3">
      <div className="relative flex flex-col gap-3 rounded-xl">
        <div className="w-full text-center text-base font-semibold">
          {label}
        </div>
        {children}
      </div>
    </section>
  );
}

// Tempat bagian halaman yang masih dimuat (fallback <Suspense>): judul
// bagian + kotak berdenyut, supaya bagian lain bisa tampil lebih dulu.
export function AssetSkeleton({
  label,
  height = "h-64",
}: {
  label: string;
  height?: string;
}) {
  return (
    <AssetLayoutGrid label={label}>
      <div
        className={`${height} relative flex w-full items-center justify-center rounded-xl bg-slate-100 ring ring-white`}
      >
        <div className="absolute inset-0 animate-pulse rounded-xl bg-slate-200/50" />
        <div className="relative">
          <AssetSectionLoader text={`Loading ${label.toLowerCase()}…`} />
        </div>
      </div>
    </AssetLayoutGrid>
  );
}
