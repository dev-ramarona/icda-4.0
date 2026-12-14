# 09. Pemeriksaan kasus manifest per kupon (`mnfest_mnfchk`)

Pemeriksaan kasus yang dulu dicatat di sheet Excel surcharge sekarang dilakukan di sistem: admin manifest
mengisi kolom admin, staff station mengirim settlement + file bukti, lalu admin memutuskan. Tidak ada data
lama, semua diisi dari sistem ini. Saat ini hanya tab **Surcharge** dengan kasus **Suspect**. Desainnya
per tab (`checkTabs` di `handler_manifest_check.go`), jadi tab lain bisa menyusul dengan alur yang sama.

## 1. Kasus Suspect
- Aturan dari sheet lama: **berat bagasi penumpang > koli × 32 kg** (`wghtbt > qntybt × 32`), dihitung
  **per penumpang**, hanya penumpang flown. Konstanta `SuspectKgPerBag` di `mnfsmr/function/rules.go`.
- Di web lama Suspect hanya dihitung saat download. Sekarang dihitung saat summary dibangun dan disimpan di
  `mnfest_mnfsmr`: `totsus` (jumlah) dan `suslst[]` (isi kupon). `psglst_psgdtl` tidak diubah.
- **Satu kasus = satu kupon**, kunci `cpnkey` = `tktnvc/cpnbvc` (tanpa tiket: `PNR <pnr> <nama>`). Baris
  ganda kupon yang sama di satu flight dihitung sekali.
- Kalau data diproses ulang dan kupon tidak lagi Suspect, isian pemeriksaannya tetap disimpan tetapi tidak
  tampil dan tidak dihitung.

## 2. Status dan alur
| Status | Arti | Diisi oleh |
|---|---|---|
| **NC** Not clear | belum dijawab station, atau dikembalikan admin | awal (tanpa dokumen) / admin |
| **P** Proses | station sudah mengirim SETTLEMENT + bukti | otomatis saat station mengirim |
| **C** Clear | admin menyatakan beres | admin |

1. Sistem menandai kupon Suspect (status NC).
2. **Admin** mengisi BAGTAG, SIGN, STAFF NAME, COMMENT, REGION, SENT EMAIL (tanggal diketik manual), per
   kupon di dialog atau sekaligus lewat CSV. **STATION = 3 huruf pertama SIGN** (mis. `PENP8E` → `PEN`).
3. Sejak SIGN terisi, kupon muncul di layar **station** itu. Station mengisi **SETTLEMENT** dan upload
   **file bukti** → status **P**. Satu kiriman boleh dipakai untuk beberapa kupon di flight yang sama.
4. **Admin** menetapkan **C**, atau **NC** dengan alasan (wajib kalau dari P). Kalau NC, station bisa mengirim
   ulang (file lama tetap ada, file baru ditambahkan).

Admin tidak bisa mengisi P. Station tidak bisa mengisi C / NC atau kolom admin.

## 3. Akses
| Permit | Untuk | Bisa |
|---|---|---|
| `PMT:FLIGHT:MANIFEST:CHECK:REVIEW` | admin manifest | lihat semua kupon flight yang lolos filter role (seperti insight), isi kolom admin, C / NC, template & upload CSV, hapus file |
| `PMT:FLIGHT:MANIFEST:CHECK:SUBMIT` | staff station | lihat kupon yang **STATION**-nya lolos filter departure role (dan filter Origin halaman), kirim settlement + file, hapus file sendiri selama belum C |

Station memakai STATION dari SIGN, **bukan departure flight**: bagasi bisa di-check-in di station lain
(through check-in), mis. OD162 KUL-DAC dengan SIGN `PENP8E` menjadi tanggung jawab PEN. Filter role lain
(airline, region) tetap dipasang ke flight. Kupon tanpa SIGN hanya terlihat admin. Kedua permit juga butuh
akses tab Surcharge di Manifest (`PMT:FLIGHT:MANIFEST:DETAIL:VIEW` + format `SURCHARGE`).

## 4. File bukti (GridFS)
- Disimpan di MongoDB yang sama, **GridFS bucket `mnfest_mnffle`** (`mnfest_mnffle.files` +
  `mnfest_mnffle.chunks`). Fitur bawaan MongoDB, tanpa biaya. Ikut `mongodump`. **Disimpan selamanya.**
- Jenis: JPG, PNG, PDF, TXT, MSG, EML. **Dicek dari isinya** (magic bytes), bukan hanya ekstensi: file lain yang
  diganti nama ditolak.
- Batas: **2 MB per file, 5 file per kiriman, 10 file per kupon.** Foto JPG/PNG di atas 300 KB dikecilkan di
  browser sebelum dikirim (sisi terpanjang 1.600 px, JPEG 80%). PDF/MSG di atas 2 MB ditolak dengan pesan
  "Compress it first".
- Dibuka lewat `/private/manifest-file/<id>` (Next meneruskan dari backend dengan token user). Backend
  memeriksa user boleh melihat kupon yang memakai file itu. JPG/PNG/PDF/TXT/EML tampil di browser
  (EML sebagai teks), MSG di-download. Header `nosniff` + CSP `sandbox`.
- File dilepas dari kupon dengan tombol hapus. File di GridFS ikut terhapus kalau tidak dipakai kupon lain.

## 5. Koleksi `mnfest_mnfchk`
Satu dokumen per `tabnme + prmkey (flight summary) + cpnkey`. Dibuat saat admin pertama kali mengisi.

| Field | Isi |
|---|---|
| `tabnme`, `prmkey`, `cpnkey` | kunci (unique) |
| `tktnvc`, `cpnbvc`, `pnrcde`, `datefl`, `airlfl`, `flnbfl`, `depart` | kupon + flight |
| `bagtag`, `signck`, `stfnme`, `coment`, `region`, `sentml` (YYMMDD) | kolom admin |
| `stncde` | STATION = 3 huruf pertama `signck` |
| `statck` | `NC` / `P` / `C` |
| `noteck` | catatan admin (alasan NC) |
| `settle`, `filelst[]`, `sbmtby`, `sbmtme` | settlement station + file (`fileid, filnme, filsze, filtyp, updtby, updtme`) |
| `updtby`, `updtme` | perubahan terakhir |
| `histck[]` | riwayat `{statck, actnck (EDIT/UPLOAD/SUBMIT/FILE), noteck, updtby, updtme}`, 50 terakhir |

Index: unique `tabnme+prmkey+cpnkey`, `tabnme+datefl`, `tabnme+statck+stncde`, `filelst.fileid`. Index versi
awal (per PNR) dihapus otomatis saat backend start. Semua perubahan juga masuk activity log
(`UPDATE / DOWNLOAD / DELETE FLIGHT MANIFEST CHECK`).

## 6. Tampilan (tab Surcharge)
- **KPI insight:** kartu baru **Suspect coupons**. Daftar flight punya kolom Suspect, Clear, Process,
  Not clear. "Need checking" = kupon Suspect yang belum C (NC + P).
- **Suspect check** (semua user tab Surcharge): total kupon, jumlah station (dari SIGN), Status C / P / NC
  (jumlah + %), NC lebih dari 3 hari setelah flight, batang distribusi, dan tabel per station (tanpa SIGN
  di paling bawah). Klik station = saring daftar kupon.
- **Suspect coupons** (permit REVIEW / SUBMIT): tabel dengan kolom sheet surcharge (STATION, MONTH, AL, FNO,
  DOT, DEP, ARR, FIRST NAME = `nmelst`, LAST NAME = `nmefst`, GROUP, TTL PAX, SEAT, VCR, CPN, CLS = `clssvc`,
  PCS = `qtotbt`, WEIGHT = `wtotbt`, BAGTAG, SURCHARGE BAG, SIGN, STAFF NAME, COMMENT, DOI = `timeis`,
  PNR CODE, PNR INTERLINE, SETTLEMENT, REGION, SENT EMAIL), STATUS di kolom pertama.
  - Saring status (All / NC / P / C), station, cari PNR / VCR / nama / SIGN.
  - **Antrian semua tanggal:** admin = menunggu review (P), station = belum dijawab (NC).
  - Klik kupon = dialog: data manifest, kolom admin + keputusan (admin), settlement + file (station),
    riwayat.

## 7. CSV (admin)
- **CSV** mengunduh semua kupon di filter halaman (atau antrian). Kolom: `Flight key`, `Coupon key`, lalu
  kolom sheet surcharge, `FILES` (link `https://<web>/private/manifest-file/<id>`, dipisah ` | `), `NOTE`,
  `UPDATED BY`, `UPDATED AT`. Tanggal bergaya `04-Nov-26`. Teks yang diawali `= + - @` diberi `'` supaya Excel
  tidak menjalankannya.
- **Upload CSV → Preview → Save.** Kolom yang dibaca: BAGTAG, SIGN, STAFF NAME, COMMENT, REGION, SENT EMAIL,
  STATUS, NOTE. Kolom yang ada di file menggantikan isian sekarang (**sel kosong = dikosongkan**), kecuali
  **STATUS kosong = tetap**. SETTLEMENT dan kolom data hanya untuk dibaca. Pemisah `,` atau `;`, Latin-1
  diterima. Batas 5 MB / 20.000 baris. Hanya filter role yang dipakai (bukan filter halaman).
- SENT EMAIL diterima sebagai `2026-11-04`, `04-Nov-26`, `4/11/2026` (hari/bulan), dll.
- Alasan baris ditolak: kunci kosong / tidak valid, bukan kasus Suspect atau di luar akses, kupon dobel,
  SIGN tidak diawali 3 huruf station, tanggal tidak valid, status bukan C / NC, status P, NC dari P tanpa NOTE.

## 8. Endpoint
| Method | Path | Permit |
|---|---|---|
| GET | `/flight/manifest-check/cases?tab=&date_start=&date_end=&airline=&departure=&queue=1` | REVIEW / SUBMIT |
| GET | `/flight/manifest-check/case?tab=&key=&cpn=` (kupon + riwayat) | REVIEW / SUBMIT |
| POST | `/flight/manifest-check?tab=` body `{items:[{key,cpn,bagtag,sign,staff,comment,region,sent,status,note}]}` | REVIEW |
| GET | `/flight/manifest-check/template?...&link_base=` | REVIEW |
| POST | `/flight/manifest-check/upload?tab=&save=0\|1` (multipart `file`) | REVIEW |
| POST | `/flight/manifest-check/submit?tab=` (multipart `key`, `cpn`…, `settlement`, `file`…) | SUBMIT |
| GET | `/flight/manifest-check/file/:id?tab=` | REVIEW / SUBMIT |
| POST | `/flight/manifest-check/file-delete?tab=` body `{key,cpn,id}` | REVIEW / SUBMIT |

Insight (`/manifest-insight`) mengirim `check` (angka C / P / NC per station) untuk tab Surcharge.

## 9. Pindah ke server
1. Import permit: `docs/import/manifest_check/manifest_check_user_permit.json` ke `user_permit`
   (`--mode upsert --upsertFields key`), lalu tambahkan **REVIEW** ke role admin manifest dan **SUBMIT** ke
   role station (role station sebaiknya punya filter departure station-nya). Permit lama
   `PMT:FLIGHT:MANIFEST:CHECK:UPDATE` tidak dipakai lagi; hapus kalau sudah sempat di-import.
2. Deploy backend + frontend. Index `mnfest_mnfchk` dibuat otomatis saat backend start. Bucket GridFS dibuat
   otomatis saat file pertama di-upload.
3. **Backfill summary** supaya `suslst` terisi: tombol **Rebuild all dates** di halaman Process (sekali, supaya tanggal yang sudah dibangun sebelum fitur ini ikut terisi), atau
   `backend.exe mnfsmr -from <tanggal data pertama> -to <kemarin>`. Sebelum itu, Suspect di tanggal lama 0.

Uji: `go test ./main/process/mnfsmr/... ./main/flight_data/handlers`. Dengan DB:
`MANIFEST_LIVE=1 go test ./main/flight_data/handlers -run TestLiveCheckFlow -v` membuat flight palsu
`ZZ9999 CGK 261208` dengan 3 kupon Suspect, menjalankan seluruh alur lewat HTTP (isi SIGN, station melihat
dan mengirim file, file palsu ditolak, review, hapus file, template + upload, insight), lalu menghapus semua
data uji termasuk file GridFS.
