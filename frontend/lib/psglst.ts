// Label error log proses passenger list (psglst_logerr), dipakai halaman
// Process dan panel Data issues di Flight
export const ERPART: Record<string, string> = {
  sssion: "Sabre login failed",
  fllstl: "Flight list failed",
  fldtil: "Flight detail failed",
  flhour: "Flight hour missing",
  blockt: "Block time missing in master",
  blockc: "Flight hour ≠ block time",
  fllist: "Flight not closed yet",
  psglst: "Passenger list failed",
  psgdtl: "Passengers incomplete",
  provnc: "Region missing in master",
};
export const DIVISION: Record<string, string> = {
  MNFEST: "Manifest",
  SLSRPT: "Sales report",
};
