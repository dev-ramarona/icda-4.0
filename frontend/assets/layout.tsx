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
