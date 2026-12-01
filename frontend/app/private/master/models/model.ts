// Query halaman master data
export type queryMasterType = {
  table: string; // sub, mis. FAREBASE
  search: string;
  date_start: string;
  date_end: string;
  page: number;
  limit: number;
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
};

export type masterRowType = Record<string, unknown> & { id?: string };

// Baris yang sedang dibuka di form. create = true untuk data baru.
// nonce berubah tiap form dibuka supaya isian sebelumnya di-reset.
export type masterFormType = {
  row: masterRowType;
  create: boolean;
  nonce: number;
};
