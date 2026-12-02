// Cek permit dari JWT. "SUPER" = semua permit.
// Key permit format icda_7: PMT_<MENU>_<METHOD>_<SUB>_<MODULE>_<ACTION>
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
  view: (sub: string) => `PMT_USER_GET_${sub}_DATA_VIEW`,
  create: (sub: string) => `PMT_USER_POST_${sub}_DATA_CREATE`,
  update: (sub: string) => `PMT_USER_PATCH_${sub}_DATA_UPDATE`,
  download: (sub: string) => `PMT_USER_GET_${sub}_DATA_DOWNLOAD`,
};

// Permit flight revenue yang dipakai halaman flight
export const PermitFlight = {
  insight: "PMT_FLIGHT_GET_REVENUE_INSIGHT_VIEW",
  aggregates: "PMT_FLIGHT_GET_REVENUE_AGGREGATES_VIEW",
  revenueDetail: "PMT_FLIGHT_GET_REVENUE_DETAIL_VIEW",
  manifestDetail: "PMT_FLIGHT_GET_MANIFEST_DETAIL_VIEW",
  aggregatesDownload: "PMT_FLIGHT_GET_REVENUE_AGGREGATES_DOWNLOAD",
  revenueDetailDownload: "PMT_FLIGHT_GET_REVENUE_DETAIL_DOWNLOAD",
  manifestDetailDownload: "PMT_FLIGHT_GET_MANIFEST_DETAIL_DOWNLOAD",
};

// Permit flight cargo (sub CARGO)
export const PermitCargo = {
  insight: "PMT_FLIGHT_GET_CARGO_INSIGHT_VIEW",
  aggregates: "PMT_FLIGHT_GET_CARGO_AGGREGATES_VIEW",
  aggregatesDownload: "PMT_FLIGHT_GET_CARGO_AGGREGATES_DOWNLOAD",
};
