// Flight Data > Manifest: insight per kasus (GET /flight/manifest-*)

export type ManifestQuery = {
  // OVERVIEW | TICKET | INFANT | PAPER | BAGGAGE | SURCHARGE | SEATASSIGN |
  // WCHR | IR | CREW | JEDDAH | BOOKED | DATACHECK
  tab?: string;
  d?: string; // tanggal akhir dipilih (URL), yyyy-mm-dd
  pd?: string; // periode: day | 7d | 30d | month | all
  ds?: string; // tanggal awal yyyy-mm-dd (dihitung dari d + pd)
  de?: string; // tanggal akhir yyyy-mm-dd (= d)
  al?: string; // airline (koma)
  og?: string; // origin / departure (koma)
};

export type ManifestTab = {
  key: string;
  title: string;
  default_days: number;
  max_days: number;
};

export type ManifestOptions = {
  tabs: ManifestTab[];
  first_date: number; // yymmdd data detail pertama
  last_date: number; // yymmdd data detail terakhir
  airlines: string[]; // pilihan filter (dari summary per flight)
  departures: string[];
  max_days: number;
};

export type ManifestKpi = {
  key: string;
  label: string;
  value: number;
  unit: "count" | "percent" | "kg" | "rate" | "hours" | "number";
  hint?: string;
  flag?: boolean; // angka "perlu dicek": merah kalau > 0
};
export type ManifestItem = {
  key: string;
  label: string;
  value: number;
  detail?: string;
  flag?: boolean;
};
export type ManifestBreakdown = {
  key: string;
  title: string;
  unit: string;
  items: ManifestItem[];
};
export type ManifestColumn = {
  key: string;
  label: string;
  kind: "text" | "number" | "date";
};

export type ManifestInsight = {
  tab: string;
  from: number;
  to: number;
  kpis: ManifestKpi[];
  trend: {
    label: string;
    flag_label?: string;
    points: { date: number; value: number; flagged: number }[];
  };
  breakdowns: ManifestBreakdown[];
  cases: {
    title: string;
    note: string;
    total: number;
    flagged: number;
    flag_note?: string;
    unit?: "flight" | "case"; // tab summary: satu baris = satu flight
    columns: ManifestColumn[];
    rows: Record<string, unknown>[]; // tab summary: key = prmkey flight
  };
  updated?: number; // YYMMDDhhmm summary terbaru di rentang
  missing?: number[]; // tanggal (yymmdd) yang summary-nya belum dibangun
  check?: ManifestCheck; // tab dengan status pemeriksaan (Surcharge)
};

// Penumpang satu flight untuk kasus satu tab (GET /flight/manifest-flight)
export type ManifestFlight = {
  title: string;
  note: string;
  total: number;
  flagged: number;
  columns: ManifestColumn[];
  rows: Record<string, unknown>[];
  key: string; // prmkey flight
};

// Pemeriksaan kasus per kupon (docs/flight/09-manifest-check.md). Tab
// Surcharge, kasus Suspect: berat bagasi penumpang > koli x 32 kg.
// NC = Not clear (belum dijawab / dikembalikan), P = Proses (station sudah
// kirim settlement + bukti), C = Clear (diputuskan admin).
export type ManifestCheckStatus = "C" | "P" | "NC";

export type ManifestCheckStation = {
  key: string; // STATION dari SIGN ("" = SIGN belum diisi)
  total: number;
  clear: number;
  process: number;
  not_clear: number;
  aged: number;
};

export type ManifestCheck = {
  label: string; // jenis kasus, mis. Suspect
  total: number;
  stations: number;
  clear: number;
  process: number;
  not_clear: number;
  aged: number; // Not clear lebih dari aged_days setelah flight
  aged_days: number;
  no_sign: number; // SIGN belum diisi admin
  updated?: number; // YYMMDDhhmm perubahan terakhir
  by_station: ManifestCheckStation[];
};

export type ManifestCheckFile = {
  id: string;
  name: string;
  size: number;
  type: "jpg" | "png" | "pdf" | "txt" | "eml" | "msg";
  by: string;
  at: number;
};

// Satu kupon = satu baris sheet surcharge
export type ManifestCheckRow = {
  key: string; // prmkey flight
  cpn: string; // kunci kupon
  station: string;
  month: number; // YYMM
  airline: string;
  flight: string;
  date: number;
  depart: string;
  arrive: string;
  first_name: string;
  last_name: string;
  group: string;
  total_pax: number;
  seat: string;
  ticket: string;
  coupon: number;
  class: string;
  pieces: number;
  weight: number;
  pax_pieces: number;
  pax_weight: number;
  bagtag: string;
  surcharge: string;
  sign: string;
  staff: string;
  comment: string;
  issued: number; // YYMMDDhhmm
  pnr: string;
  pnr_interline: string;
  status: ManifestCheckStatus;
  note: string;
  settlement: string;
  region: string;
  sent: number; // YYMMDD
  files: ManifestCheckFile[];
  updated_by: string;
  updated_at: number;
  submitted_by: string;
  submitted_at: number;
  can_edit: boolean; // admin
  can_submit: boolean; // station
};

export type ManifestCheckCases = {
  label: string;
  rows: ManifestCheckRow[];
  total: number;
  limit: number;
  counts: { clear: number; process: number; not_clear: number };
  queue: boolean;
  can_review: boolean;
  can_submit: boolean;
  from: number;
  to: number;
};

export type ManifestCheckHistory = {
  statck: ManifestCheckStatus;
  actnck: "EDIT" | "UPLOAD" | "SUBMIT" | "FILE";
  noteck?: string;
  updtby: string;
  updtme: number;
};

// Isian admin satu kupon (undefined = tidak diubah)
export type ManifestCheckEdit = {
  key: string;
  cpn: string;
  bagtag?: string;
  sign?: string;
  staff?: string;
  comment?: string;
  region?: string;
  sent?: string; // yyyy-mm-dd, "" = kosong
  status?: "" | "C" | "NC";
  note?: string;
};

// Hasil upload CSV (preview atau simpan)
export type ManifestCheckUpload = {
  rows: number;
  valid: number;
  changed: number;
  unchanged: number;
  rejected: number;
  clear: number;
  process: number;
  not_clear: number;
  saved: boolean;
  errors: { line: number; flight?: string; cpn?: string; reason: string }[];
};
