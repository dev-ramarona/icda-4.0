// Query halaman master data
export type queryMasterType = {
  search: string;
  date_start: string;
  date_end: string;
  page: number;
  limit: number;
  blank?: string; // "1" = hanya baris yang perlu dilengkapi (table.blank)
  eq?: Record<string, string>; // nilai persis field key (link dari Pending errors)
};

// Data yang dicari proses tapi belum lengkap di master (dari Pending errors)
export type masterMissingType = {
  values: Record<string, string>; // field key, mis. routfl + plntyp
  count: number; // jumlah pending error
  first: number; // yymmdd
  last: number; // yymmdd
  exists: boolean; // baris ada tapi nilainya kosong
};

// Definisi kolom dari backend (handler_master_table.go)
export type masterFieldType = {
  key: string;
  label: string;
  kind: string; // text / int / decimal / money / yymmdd / yymmddhhmm
  type: "string" | "int32" | "int64" | "double" | "date";
  is_key: boolean;
  edit: boolean;
  required: boolean;
  max?: number;
  upper?: boolean;
  options?: string[];
  hint?: string;
  virtual?: boolean; // hanya ada di form create
};

export type masterTableType = {
  sub: string;
  title: string;
  description: string;
  fields: masterFieldType[];
  date_field?: string;
  search?: string[]; // key field yang dicari oleh kolom search
  key_edit: boolean;
  read_only: boolean;
  can_create: boolean;
  can_update: boolean;
  can_download?: boolean;
  upload?: boolean; // tabel bisa upload CSV
  can_upload?: boolean; // upload: tabel upload + permit CREATE dan UPDATE
  can_delete?: boolean; // hapus: tabel delete + permit UPDATE
  sync_note?: string; // apa yang ikut berubah setelah simpan (mis. Join Flight)
  blank?: string; // field yang kosong = baris perlu dilengkapi (tampil paling atas)
  missing?: { erpart: string; keys: string[] }; // daftar Missing from master
};

// Hasil upload CSV master (preview / simpan)
export type masterUploadType = {
  rows: number;
  new: number;
  update: number;
  same: number;
  rejected: number;
  errors: { line: number; key: string; reason: string }[];
  changes: {
    line: number;
    key: string;
    action: "new" | "update";
    values: Record<string, string>;
  }[];
  saved: boolean;
  synced: number; // baris data penumpang yang ikut berubah
  note?: string;
  date_order: "" | "dmy" | "mdy"; // urutan hari/bulan yang dipakai
};

// Urutan hari/bulan tanggal di CSV (Excel mengikuti pengaturan regional)
export type masterDateOrder = "auto" | "dmy" | "mdy";

export type masterRowType = Record<string, unknown> & { id?: string };

// Baris yang sedang dibuka di form. create = true untuk data baru.
// nonce berubah tiap form dibuka supaya isian sebelumnya di-reset.
export type masterFormType = {
  row: masterRowType;
  create: boolean;
  nonce: number;
};
