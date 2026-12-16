# Perbaikan data Error (Revenue Error / Manifest Error)

Pengganti `FncPsglstPsgdtlUpload` web lama. Alur: halaman **Flight → Revenue** atau **Flight → Manifest**, bagian
**Detail**, pilih format **Revenue Error** / **Manifest Error** → **Download** → perbaiki di Excel → **Upload fixes**
→ Preview → Save.

## Siapa

| Permit | Diberikan ke |
|---|---|
| `PMT:FLIGHT:REVENUE:DETAIL:UPLOAD` | SUPER (stephen, admin, dst. — SUPER = semua hal) |
| `PMT:FLIGHT:MANIFEST:DETAIL:UPLOAD` | role RUSTAM (`RLE:MANIFEST-MASTER-CHECK:ALL:DOWNLOAD:ALL`), role MIDAR (`RLE:MANIFEST-MASTER:ALL:DOWNLOAD:NONE`, format hanya Manifest Ticket + Manifest Error) |

Tetap butuh permit VIEW Detail sub itu dan format Error-nya. Baris hanya boleh di dalam cakupan role (filter
region dsb.); di luar itu ditolak "passenger not found".

## Kolom yang boleh diperbaiki (lainnya diabaikan, hanya referensi)

| Revenue Error (`SLSERR`) | Manifest Error (`MNFERR`) |
|---|---|
| `ntafvc`, `yqtxvc`, `yrtxvc`, `qsrcvc`: **IDR final sesudah prorata** | `tktnvc` (13 digit, tanpa `+`) |
| `ntacrr`, `ntacrt`, `taxcrr`, `taxcrt`: info mata uang + rate (disimpan, tidak mengonversi) | `cpnbvc` (1–4), `statvc` (daftar tetap) |
| `isitnr` (kosong / CREW / NONREV / STAFF / ZEROFB) | `airlvc`, `flnbvc`, `routvc` (`AAA-BBB`), `timeis` (`2026-09-17 21:30`) |
| | `rmkusr`: ditambahkan di belakang (`lama | baru`), tidak menimpa |

Read-only (keputusan 2026-12-14): `frcalc` (jarang berpengaruh, data biasanya hanya belum lengkap / fare IT),
`routvc`/`frrate`/`routac` di revenue (turunan), `provnc` (Master Region), `isitct` (halaman Charter), dll.

## Aturan

- Kolom dicocokkan lewat **nama header** (label download, mis. `NTA VCR`, atau key `ntafvc`); urutan bebas.
  Kolom `Primary key` wajib. Angka menerima `1014735`, `1,014,735.50`, `1.014.735,50`.
- **Tidak ada upsert**: prmkey yang tidak ada ditolak per baris. Save hanya kalau tidak ada baris ditolak.
- Setiap baris yang di-upload menjadi **CLEAR** (`slsrpt` / `mnfest`), `updtby` = user, `noteup` + `UPLOAD SLSERR|MNFERR YYMMDD`.
  Baris yang sudah CLEAR tanpa perubahan tidak disentuh.
- Revenue: total `totnta`, `tottyq`, `tottyr`, `totqfr` di `psglst_psgsmr` flight itu dihitung ulang dari psgdtl
  (penumpang flown, sama dengan proses). Summary Manifest flight itu dibangun ulang di belakang.
- Manifest yang mengubah tiket / coupon / rute: `slsrpt` penumpang itu kembali `NOT CLEAR` + `noterr`
  `MANIFEST FIXED, CHECK REVENUE` supaya revenue mengecek ulang.
- Activity log: `UPDATE FLIGHT <SUB> DETAIL`, target `SLSERR:<file>`, ringkasan jumlah baris.

## Pengaman anomali (revenue terutama)

Batas diukur dari data (persentil 99,9 per penumpang per segmen: NTA ~7,3 jt, YQ ~2,5 jt, YR ~0,4 jt, Q ~1,3 jt,
rate 0–1,5). Dua lapis:

1. **Ditolak** (baris gagal): NTA > 50.000.000, YQ > 20.000.000, YR > 5.000.000, Q > 20.000.000 IDR per penumpang
   per segmen; rate > 10; `timeis` di masa depan.
2. **Peringatan** (Save diblok sampai user mencentang "I checked these values", backend `confirm=1`):
   - nilai > 4× atau < 1/10 median airline + rute (90 hari sebelum tanggal terakhir di file, data yang bukan
     NOT CLEAR, minimal 5 pembanding);
   - nilai naik > 5× atau turun < 1/10 dari nilai sekarang;
   - NTA jadi 0 untuk penumpang flown yang bukan non-rev;
   - manifest: tiket + coupon sudah dipakai penumpang lain; tiket terbit setelah jam terbang.

## Angka tidak wajar dibersihkan otomatis

Semua nilai `*vc` sudah IDR. Baris dengan nilai di atas batas mutlak di atas (`fncApndix.OutlierClean`):
nilai itu **di-0-kan sementara**, nilai asli dicadangkan di `olrbkp`, `slsrpt` = NOT CLEAR dan `noterr` +
`AMOUNT OUT OF RANGE: NTA 18,098,551,284` (masuk Revenue Error untuk diperbaiki lewat Upload fixes), total psgsmr
dihitung ulang, summary dibangun ulang. Berjalan:

- setelah setiap proses psglst (tanggal + airline yang diproses), sesudah perbaikan manual dipasang lagi;
- di job summary (Build missing / Rebuild all dates / CLI) sebelum tiap tanggal dibangun. Log tanggal
  (`mnfest_mnflog.olrchk`) menandai tanggal yang sudah diperiksa; tanggal yang belum = dianggap "missing", jadi
  **Build missing dates di server memeriksa semua data lama sekali**, lalu hanya tanggal baru.

Panel Manifest summary menampilkan jumlah baris yang di-0-kan.

**Duplikat psgdtl (temuan 2026-12-14):** sebagian penumpang ada dua kali dengan prmkey lama (web lama,
`260427705DPS32D`) dan baru (`260427IU705DPS32D`), 22 tanggal (terbanyak 27 Apr). psgsmr dari proses hanya
menjumlahkan yang baru, jadi `RecalcSmr` juga: kalau dua format ada di satu flight, hanya prmkey baru yang
dihitung. 2 dari 3 angka fantastis lama ada di salinan lama (IU705 27 Apr), total revenue tidak terpengaruh.
Detail & summary Manifest (dibaca dari psgdtl) masih menghitung salinan lama: perlu dibersihkan terpisah.

## Ringkasan error proses di halaman Flight (tahap 2, versi akhir)

Paling bawah halaman Revenue / Manifest, untuk penanggung jawab error: kartu **jumlah pending error proses per
jenis**, hanya divisi halaman itu: Revenue = Sales report (flight hour, block time, region, flight detail),
Manifest = Manifest (Sabre login, flight list, flight not closed, passenger list, passengers incomplete), dan hanya
kalau role menangani divisi itu. Klik kartu -> `/private/process/psglst
?d=all&ep=<jenis>&dv=<divisi>` (Pending errors terfilter jenis itu, semua tanggal); tombol Open Process page.

Halaman Process: filter Pending errors **Problem** (jenis + jumlah), **Division**, tanggal atau **All dates**.
Penanggung jawab error tanpa permit proses (RUSTAM, MIDAR: role diberi `PMT:PROCESS:PSGLST:DATA:VIEW`) hanya
melihat divisinya (backend membatasi `erdvsn`) dan bisa memperbaiki error divisinya;
tombol jalankan proses penuh tetap untuk permit CREATE.

### Perbaikan Pending errors (per baris atau ceklis sekaligus)

Komponen `frontend/app/private/process/ui/psglst/errors.tsx`, backend `POST /flight/issues/fix {prmkeys, action}`
(`handler_flight_issues.go`, logika di `backend/main/process/psglst/function/fixerr.go`). Maks 1000 error per
permintaan; yang lewat Sabre maks 100 error / flight. Error yang tidak cocok dengan aksinya dilewati (Skip) + alasan.

| Aksi | Untuk | Cara kerja |
|---|---|---|
| **Retry** | Manifest + error lain (bukan blockt) | Proses ulang penuh lewat Sabre. Error satu flight digabung jadi satu run; lebih dari satu flight = antrean berurutan (`StartQueue`, status `mode=queue`). Tanggal maks H-`Mxdays`. |
| **Flight hour** | `flhour`, `blockc` | Hanya perintah flight hour Sabre (satu session per airline, `mode=flhour`). Hasil ke `apndix_flhour`, psgsmr + psgdtl `flhour`, lalu dibandingkan dengan Block Time. Tanggal maks H-`Mxdays`. |
| **Recheck** | `blockc`, `blockt`, `flhour`, `provnc` | Tanpa Sabre, semua tanggal. blockc: flight hour vs `apndix_blockt` (kelompok pesawat dari `seatcn` psgsmr, `PlntypOf`). blockt: Block Time sudah ada? lalu dibandingkan dengan flight rute itu di tanggal error (bisa memunculkan blockc). flhour: dari Block Time, kalau tidak ada dari Master Flight Hour (urutan proses). provnc: region dari `apndix_provnc` ke psgdtl + psgsmr flight itu, summary manifest dibangun ulang (antrean). |
| **Ignore** | semua | `erstat=Ignore`, `erignr/updtby` = user. Muncul lagi hanya kalau proses berikutnya menemukannya. |

Error yang di-Ignore tidak dimunculkan lagi oleh Recheck / Flight hour. Download CSV: `GET /process/psglst/errlog/download`
(filter sama dengan daftar, tanpa batas 1000 baris; target `process-errlog`).

Endpoint: `GET /icda/v1/flight/issues/summary` (jumlah per erpart + divisi), `GET /process/psglst/errlog`
`?datefl=&erpart=&erdvsn=` (+ `parts`, `divisions`), `GET /process/psglst/errlog/download`, `POST /flight/issues/fix {prmkeys, action}`
(`POST /flight/issues/run` lama tetap ada, tidak dipakai halaman).

### Link ke master

Error yang diperbaiki di master punya tombol **Master** per baris (hanya kalau role boleh create/update tabel itu):

| Error | Tabel | Form yang terbuka |
|---|---|---|
| Region missing | Region | Edit route itu (proses sudah menambah route dengan region kosong) |
| Block time missing, Flight hour ≠ block time | Block Time | Edit route + plane type; Create terisi key-nya kalau belum ada |
| Flight hour missing | Flight Hour | Edit / Create airline + flight + route |

URL: `/private/master/<tabel>?eq_<field>=<nilai>&open=1&from=errors&ep=<erpart>`. `eq_*` = filter persis field key
(`GET /master/data/:sub?eq_routfl=...`), `open=1` dibuang dari URL setelah form terbuka, `from=errors` menampilkan tombol
**Back to pending errors** (lalu **Recheck**). Plane type kosong (seat config kosong) tidak ikut dicocokkan, sama dengan proses.

Di halaman master:
- **Region** (`Blank: "provnc"`): baris tanpa region paling atas + kuning, jumlahnya di atas tabel, filter `blank=1`.
- **Block Time / Flight Hour** (`Missing`): kotak **Missing from master** = kelompok key dari Pending errors
  (`blockt` / `flhour`) yang di master belum ada / nilainya 0, dengan tombol Create / Edit.
  Endpoint `GET /master/missing/:sub` (permit VIEW). Yang sudah lengkap di master tidak tampil (tinggal Recheck).

## Nilai manual menang + cadangan

Di psgdtl: `mnlval` = nilai manual per field (+ status CLEAR), `mnlbkp` = nilai sebelum diperbaiki. Setelah proses
psglst menulis ulang satu tanggal, `ManualApplyDate` memasang `mnlval` lagi dan **memperbarui `mnlbkp` dengan nilai
Sabre terbaru** (jadi kalau perbaikan dibatalkan, data kembali ke Sabre terbaru), lalu total psgsmr dihitung ulang.
Urutan setelah proses: perbaikan manual → charter → summary.

Endpoint: `POST /icda/v1/flight/details/upload?format=<FMT ...:ERROR>&save=0|1` (multipart `file`).
Kode: `backend/main/flight_data/handlers/handler_flight_fix.go`, `backend/main/process/apndix/function/manual.go`.

Tahap 3 (selesai): pemilih format / tab berkelompok + jumlah, lihat `docs/FRONTEND_CONVENTIONS.md` bagian `AssetGroupPicker`.
