// ============================================================
// Skema user format icda_7 (user_account, user_role, user_permit,
// user_format, user_menu). Semua data memakai field `key`.
// ============================================================

// Menu di JWT: hanya key sub yang boleh dibuka user
export type menuClaimType = {
  key: string;
  title: string;
  detail: string;
  description: string;
  path: string;
  icon: string;
  subs: string[];
};

// Menu lengkap dari /user/menus (pilihan menu/sub di form)
export type menusType = {
  key: string;
  title: string;
  detail: string;
  description: string;
  path: string;
  icon: string;
  sequence: number;
  sub: { key: string; title: string; description: string }[];
  status: string;
};

// Key = PMT:<MENU>:<SUB>:<MODULE>:<ACTION>, dibentuk backend.
// Endpoint = path route backend (keterangan).
export type permitsType = {
  key: string;
  title: string;
  description: string;
  menu: string;
  method: string;
  sub: string;
  module: string;
  action: string;
  endpoint: string;
  status: string;
  created: number;
  updated: number;
  createn: boolean;
};

export type filtersType = {
  field: string;
  operator: string;
  value: string[];
};

// Key = RLE:<MODUL>:<REGION>:<AKSES>:<EDIT>. filters kosong = semua data
export type rolesType = {
  key: string;
  title: string;
  description: string;
  permits: string[];
  formats: string[];
  filters: filtersType[];
  status: string;
  created: number;
  updated: number;
  createn: boolean;
};

// Key = FMT:<MENU>:<SUB>:<MODULE>:<NAMA>
export type formatsType = {
  key: string;
  title: string;
  description: string;
  menu: string;
  sub: string;
  module: string;
  fields: string[];
  status: string;
  created: number;
  updated: number;
  createn: boolean;
};

export type accountsType = {
  username: string;
  password: "";
  email: string;
  namefull: string;
  role: string;
  status: string;
  created: number;
  updated: number;
  createn: boolean;
};

export type infoType = {
  permits: permitsType[];
  role: string;
  title: string;
  formats: formatsType[];
  filters: filtersType[];
};

export type queryUserType = {
  search: string;
  page: number;
  limit: number;
  issue?: string; // "1" = hanya data yang perlu perhatian
};

// Ringkasan satu sub untuk kartu KPI (GET /user/summary)
export type userSummaryType = {
  total: number;
  active: number;
  passive: number;
  inactive: number;
  issues: number;
  new_30d?: number;
  avg_permits?: number;
  top_menu?: string;
  top_menu_count?: number;
  today?: number; // log: aksi hari ini
  failed_7d?: number; // log: login gagal 7 hari terakhir
};

// Activity log (GET /user/logs). time = YYYYMMDDHHmmss
export type logChangeType = { field: string; old?: unknown; new?: unknown };
export type logsType = {
  time: number;
  username: string;
  role?: string;
  action: string;
  menu?: string;
  sub?: string;
  module?: string;
  method: string;
  path: string;
  params?: Record<string, string>;
  target?: string;
  changes?: logChangeType[];
  result: number;
  ip?: string;
  duration_ms: number;
};

export type queryLogType = {
  search: string;
  page: number;
  limit: number;
  date_start: string; // YYYY-MM-DD
  date_end: string;
  username: string;
  action: string;
  menu: string;
  issue?: string; // "1" = hanya login gagal
};

export const LOG_ACTIONS = [
  "LOGIN",
  "LOGIN_FAILED",
  "PASSWORD",
  "VIEW",
  "DOWNLOAD",
  "CREATE",
  "UPDATE",
  "DELETE",
];
// Key = sub USER (ACCOUNT / ROLE / FORMAT / PERMIT), hanya yang boleh dilihat
export type userSummariesType = Partial<Record<string, userSummaryType>>;
