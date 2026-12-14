// Tipe modul Process (backend /icda/v1/process/*)

export type PsglstConfig = {
  airlines: string[];
  maxsession: number;
  maxdays: number; // tanggal terbang paling lama H-maxdays
  ready: boolean;
};

export type PsglstParams = {
  datefl: number; // YYMMDD
  airlfl: string;
  depart: string;
  flnbfl: string;
  worker: number; // 0 = otomatis
  prmkey: string; // error log yang di-retry
  erignr: string; // error log yang di-ignore
};

export type PsglstJob = {
  running: boolean;
  jobid: string;
  params: PsglstParams & { updtby?: string };
  airlfl: string;
  progress: number;
  flndone: number;
  flntotl: number;
  flnfail: string[];
  startd: string;
  finshd: string;
  result: "" | "Done" | "Failed" | "Error";
  errmsg: string;
  pending: number;
  dbfail: number;
  smrsts: string; // hasil update summary manifest setelah proses
};

export type PsglstErrlog = {
  prmkey: string;
  erstat: string;
  erpart: string;
  ersrce: string;
  erdvsn: string;
  dateup: number;
  timeup: number;
  datefl: number;
  airlfl: string;
  depart: string;
  flnbfl: string;
  paxdif: string;
  flstat: string;
  flhour: number;
  blockt: number;
  plntyp: string;
  routfl: string;
};

export type PsglstActlog = {
  datefl: number;
  dateup: number;
  timeup: number;
  statdt: string;
};

// Summary manifest (mnfest_mnfsmr): rebuild manual per rentang tanggal
export type MnfsmrJob = {
  running: boolean;
  datefr: number; // YYMMDD
  dateto: number;
  datenw: number; // tanggal yang terakhir selesai
  mode?: "" | "missing" | "full"; // missing = hanya tanggal yang belum lengkap
  totday: number;
  dayfin: number;
  totflt: number;
  totrow: number;
  outlrs?: number; // angka revenue tidak wajar yang di-0-kan + ditandai Revenue Error
  startd: string;
  finshd: string;
  result: "" | "Done" | "Error";
  errmsg: string;
  updtby: string;
};

export type MnfsmrLog = {
  datefl: number;
  totflt: number; // flight di summary
  srcrow: number; // baris psgdtl
  updtme: number; // YYMMDDhhmm
  updtby: string;
};

export type MnfsmrStatus = {
  status: MnfsmrJob;
  logs: MnfsmrLog[];
  totday: number; // jumlah tanggal yang sudah dibangun
  oldest: number; // tanggal tertua yang sudah dibangun (0 = belum ada)
};
