// Ringkasan pending error proses (GET /flight/issues/summary).
// Divisi: SLSRPT = revenue (sales report), MNFEST = manifest.
export type IssueDivision = "SLSRPT" | "MNFEST";

export type IssuePart = {
  part: string; // erpart (flhour, provnc, ...)
  division: IssueDivision;
  count: number;
  latest: number; // yymmdd terbaru
};

export type IssueSummaries = {
  divisions: IssueDivision[];
  parts: IssuePart[];
};
