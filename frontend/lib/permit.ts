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
};

// Permit halaman Cargo (sub CARGO)
export const PermitCargo = {
  insight: "PMT:FLIGHT:CARGO:INSIGHT:VIEW",
  aggregates: "PMT:FLIGHT:CARGO:AGGREGATES:VIEW",
  aggregatesDownload: "PMT:FLIGHT:CARGO:AGGREGATES:DOWNLOAD",
};
