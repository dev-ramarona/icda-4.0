// Flight Data > Manifest: insight per kasus (GET /flight/manifest-*)

export type ManifestQuery = {
  tab?: string; // OVERVIEW | INFANT | PAPER | BAGGAGE | WCHR | IR | CREW | DATACHECK
  ds?: string; // tanggal awal yyyy-mm-dd
  de?: string; // tanggal akhir yyyy-mm-dd
  al?: string; // airline (koma)
  og?: string; // origin / departure (koma)
};

export type ManifestTab = {
  key: string;
  title: string;
  default_days: number;
  max_days: number; // Baggage 7 hari (data besar), lainnya 31
};

export type ManifestOptions = {
  tabs: ManifestTab[];
  first_date: number; // yymmdd data detail pertama
  last_date: number; // yymmdd data detail terakhir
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
    columns: ManifestColumn[];
    rows: Record<string, unknown>[];
  };
};
