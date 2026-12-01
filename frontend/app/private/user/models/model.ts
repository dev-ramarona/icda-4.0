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

// Key = PMT_<MENU>_<METHOD>_<SUB>_<MODULE>_<ACTION>, dibentuk backend
export type permitsType = {
  key: string;
  title: string;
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

// filters kosong = semua data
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

export type formatsType = {
  key: string;
  title: string;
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
  config: string;
  page: number;
  limit: number;
};
