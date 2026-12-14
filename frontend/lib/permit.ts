// Cek permit dari JWT. "SUPER" = semua permit.
// Key permit format icda_7: PMT:<MENU>:<SUB>:<MODULE>:<ACTION>
export function LibHasPermit(
  permitkey: string[] | undefined,
  ...keys: string[]
) {
  if (!permitkey) return false;
  if (permitkey.includes("SUPER")) return true;
  return keys.some((key) => permitkey.includes(key));
}

// Permit modul user (sub = ACCOUNT / ROLE / FORMAT / PERMIT)
export const PermitUser = {
  view: (sub: string) => `PMT:USER:${sub}:DATA:VIEW`,
  create: (sub: string) => `PMT:USER:${sub}:DATA:CREATE`,
  update: (sub: string) => `PMT:USER:${sub}:DATA:UPDATE`,
  download: (sub: string) => `PMT:USER:${sub}:DATA:DOWNLOAD`,
};

// Permit flight revenue yang dipakai halaman flight
export const PermitFlight = {
  insight: "PMT:FLIGHT:REVENUE:INSIGHT:VIEW",
  aggregates: "PMT:FLIGHT:REVENUE:AGGREGATES:VIEW",
  revenueDetail: "PMT:FLIGHT:REVENUE:DETAIL:VIEW",
  manifestDetail: "PMT:FLIGHT:MANIFEST:DETAIL:VIEW",
  aggregatesDownload: "PMT:FLIGHT:REVENUE:AGGREGATES:DOWNLOAD",
  revenueDetailDownload: "PMT:FLIGHT:REVENUE:DETAIL:DOWNLOAD",
  manifestDetailDownload: "PMT:FLIGHT:MANIFEST:DETAIL:DOWNLOAD",
  // Pemeriksaan kasus manifest per kupon: admin manifest (isi kolom admin,
  // tetapkan Clear / Not clear) dan staff station (settlement + bukti)
  manifestCheckReview: "PMT:FLIGHT:MANIFEST:CHECK:REVIEW",
  manifestCheckSubmit: "PMT:FLIGHT:MANIFEST:CHECK:SUBMIT",
};

// Permit halaman Cargo (sub CARGO)
export const PermitCargo = {
  insight: "PMT:FLIGHT:CARGO:INSIGHT:VIEW",
  aggregates: "PMT:FLIGHT:CARGO:AGGREGATES:VIEW",
  aggregatesDownload: "PMT:FLIGHT:CARGO:AGGREGATES:DOWNLOAD",
};

// Permit modul Process
export const PermitProcess = {
  psglstView: "PMT:PROCESS:PSGLST:DATA:VIEW",
  psglstRun: "PMT:PROCESS:PSGLST:DATA:CREATE",
};

// Halaman pertama Flight data yang boleh dibuka (Revenue -> Manifest -> Cargo).
// Link menu langsung ke sini, bukan ke /private/flight yang lalu di-redirect
// server: redirect saat navigasi membuat Next mengosongkan halaman dulu
// (layar blank tanpa loader) sebelum halaman tujuan muncul.
export function flightHome(permitkey: string[] | undefined) {
  const can = (...keys: string[]) => LibHasPermit(permitkey, ...keys);
  if (
    can(
      PermitFlight.insight,
      PermitFlight.aggregates,
      PermitFlight.revenueDetail,
    )
  )
    return "/private/flight";
  if (can(PermitFlight.manifestDetail)) return "/private/flight/manifest";
  if (can(PermitCargo.insight, PermitCargo.aggregates))
    return "/private/flight/cargo";
  return "/private/flight";
}

// Href menu (navbar & beranda) dari path menu di DB, tanpa melewati redirect
export function menuHref(path: string, permitkey: string[] | undefined) {
  const seg = path.replace(/^\/+|\/+$/g, "");
  if (seg === "flight") return flightHome(permitkey);
  if (seg === "process") return "/private/process/psglst";
  return "/private/" + seg;
}

// Permit tabel master. Upload CSV butuh CREATE dan UPDATE sekaligus.
export const PermitMaster = {
  create: (sub: string) => `PMT:MASTER:${sub}:DATA:CREATE`,
  update: (sub: string) => `PMT:MASTER:${sub}:DATA:UPDATE`,
  canUpload: (permitkey: string[] | undefined, sub: string) =>
    LibHasPermit(permitkey, PermitMaster.create(sub)) &&
    LibHasPermit(permitkey, PermitMaster.update(sub)),
};

// Upload perbaikan data Error (Revenue Error / Manifest Error)
export const PermitFix = {
  revenue: "PMT:FLIGHT:REVENUE:DETAIL:UPLOAD",
  manifest: "PMT:FLIGHT:MANIFEST:DETAIL:UPLOAD",
};

// User yang menangani error data (panel Data issues di Flight)
export function handlesIssues(permitkey: string[] | undefined) {
  return LibHasPermit(
    permitkey,
    PermitFix.revenue,
    PermitFix.manifest,
    PermitProcess.psglstRun,
  );
}
