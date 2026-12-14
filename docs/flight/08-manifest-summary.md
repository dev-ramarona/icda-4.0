# 08. Summary manifest per flight (`mnfest_mnfsmr`)

Insight Manifest ([07-manifest-cases.md](07-manifest-cases.md)) membaca summary ini, bukan `psglst_psgdtl` langsung.
Ini bukan cache: summary adalah koleksi tetap yang dibangun ulang per tanggal dari psgdtl, sama seperti `psglst_psgsmr`.

Kode: `backend/main/process/mnfsmr` (`model`, `function`). Aturan kasus (infant, seat assignment, bagasi) ada di
`function/rules.go` dan dipakai juga oleh tabel detail dan daftar penumpang per flight, jadi angkanya selalu sama.

## 1. Koleksi

| Koleksi | Isi | Index |
|---|---|---|
| `mnfest_mnfsmr` | satu dokumen per flight (tanggal + airline + flight + depart) | `{prmkey}` unik, `{datefl, airlfl}`, `{datefl, provnc}`, `{datefl, depart}` |
| `mnfest_mnflog` | satu dokumen per tanggal yang sudah dibangun: `datefl`, `totflt`, `srcrow`, `updtme`, `updtby` | `{datefl}` unik |
| `mnfest_mnflck` | lock rebuild (satu dokumen, punya masa berlaku 15 menit) | - |
| `mnfest_mnfchk` | pemeriksaan kasus per kupon (NC / P / C, kolom admin, settlement station), lihat [09-manifest-check.md](09-manifest-check.md) | `{tabnme, prmkey, cpnkey}` unik, `{tabnme, datefl}`, `{tabnme, statck, stncde}`, `{filelst.fileid}` |
| `mnfest_mnffle.files` / `.chunks` | GridFS: file bukti pemeriksaan dari station (disimpan selamanya) | dibuat driver |

Index dibuat otomatis saat backend start dan sebelum backfill CLI. Koleksi lama tidak diubah.

`prmkey` = `airlfl + flnbfl + depart + datefl`, **sama dengan `prmkey` `psglst_psgsmr`** (mis. `JT2792CGK261208`).
`prmkey` di `psglst_psgdtl` berbeda: itu kunci per penumpang (`261208JT30CGK19C`).

## 2. Field `mnfest_mnfsmr`
Gaya nama legacy 6 huruf. Angka 0 dan daftar kosong tidak disimpan. Daftar disimpan sebagai array
`[{keystr, totcnt}]` (maksimal 50 kunci per flight, terbesar dulu).

| Kelompok | Field |
|---|---|
| Kunci | `prmkey`, `airlfl`, `airtyp`, `depart`, `flnbfl`, `ndayfl`, `datefl`, `mnthfl`, `timefl`, `provnc`, `routfl`, `seatcn` |
| Penumpang | `totpsg` (semua baris), `totfln` (flown), `totnfl` (tidak flown), `bookdc` (booked C, bisnis), `bookdy` (booked Y) |
| Infant | `totinf`, `infage` (umur ≥ 2), `infntk` (tanpa tiket infant), `infflg` (infant yang perlu dicek), `infstt[]` |
| Paper ticket | `totppr`, `pprofc[]` (kantor), `pptagt[]` (agen) |
| Bagasi per PNR | `totbpn` (PNR berbagasi), `bagpax`, `totbqt` (koli), `totbwt` (kg), `totfwt` (gratis), `totpwt` (bayar), `excpnr` / `excwgt` (di atas gratis), `unppnr` / `unpwgt` (belum bayar), `totebt` / `ebtwgt` (EBT) |
| Suspect (per penumpang) | `totsus`, `suslst[]` = kupon dengan `wghtbt > qntybt × 32` `{cpnkey, tktnvc, cpnbvc, clssvc, pnrcde, pnritl, nmelst, nmefst, groupc, totpax, seatpx, arrivl, qtotbt, wtotbt, qntybt, wghtbt, timeis}` (kasus Surcharge yang diperiksa) |
| Wheelchair | `totwch`, `wcharv[]` (tujuan) |
| Irregularity | `totirr`, `codeir[]` |
| Staff / non-rev | `totstf`, `totnrv` |
| Data check | `totntc` (NOT CLEAR, semua baris), `notrsn[]` (alasan `noterr`) |
| Ticket | `vcrnil` (flown tanpa tiket), `vcrunu` (kupon bukan USED), `totinv` (INVL), `totexc` (EXCH), `tottrx` (transit `isittx=TX`), `vcrstt[]` |
| Seat assignment | `sasclr`, `sasunc`, `sasnte[]` (alasan) |
| Jeddah | `totjed` (`routvf` lewat JED), `jedntr` (tanpa tour code), `jedinf`, `jedtur[]` |
| Proses | `srcrow` (baris psgdtl yang dibaca), `updtme` (YYMMDDhhmm rebuild) |

Kecuali Data check dan jumlah penumpang, semua kasus dihitung dari penumpang flown (`isitfl=F`).

## 3. Kapan dibangun
Tidak ada jadwal otomatis. Tiga jalur, semua memakai fungsi yang sama:

1. **Otomatis setelah Process psglst.** Setelah proses selesai menulis psgdtl, summary dibangun ulang untuk
   tanggal + airline (+ departure / flight kalau proses dibatasi) yang baru diproses, termasuk Retry / Ignore.
   Hasilnya tampil di panel Status ("Manifest summary updated: N flights").
2. **Tombol di halaman Process › Passenger list**, panel **Manifest summary** paling bawah. Rentangnya dari
   tanggal flight pertama di `psglst_psgdtl` sampai kemarin. Dua pilihan:
   - **Build missing dates** (body `{"all": true, "missing": true}`): hanya tanggal yang belum lengkap. Satu
     tanggal dianggap lengkap kalau jumlah baris psgdtl tanggal itu sama dengan `srcrow` di `mnfest_mnflog`.
     Jadi yang dibangun: tanggal yang belum pernah dibangun, yang baru sebagian (rebuild satu flight setelah
     proses), dan yang datanya berubah sejak dibangun. Kalau semua sudah lengkap, tidak ada yang dijalankan
     (respon `{"nothing": true}`) dan panel menampilkan "Nothing to do".
   - **Rebuild all dates** (body `{"all": true}`): semua tanggal dibangun ulang, juga yang sudah lengkap. Ada
     konfirmasi. Dipakai kalau aturan summary berubah (mis. rumus Suspect).
   Berjalan di background dengan progres per tanggal.
   Butuh `PMT:PROCESS:PSGLST:DATA:CREATE`, tercatat di activity log (`CREATE PROCESS MNFSMR`). Panel menampilkan
   jumlah tanggal yang sudah dibangun (tertua – terbaru). Endpoint yang sama masih menerima `datefr`/`dateto`.
3. **Backfill dari command line** (untuk mengisi semua data lama, sekali):
   ```
   cd backend
   backend.exe mnfsmr -from 250101 -to 261208
   ```
   Membaca `.env` yang sama, membangun satu tanggal per langkah, mencetak progres, lalu keluar (server tidak start).
   Boleh dijalankan saat server hidup.

Cara rebuild satu scope: baca psgdtl scope itu, hitung per flight di Go, upsert per `prmkey`, lalu hapus flight di
scope yang sudah tidak ada. Dokumen lama tetap terbaca selama rebuild, jadi dashboard tidak pernah kosong.

**Lock.** Hanya satu rebuild berjalan, juga kalau backend lebih dari satu instance di belakang load balancer atau CLI
jalan bersamaan dengan server. Rebuild setelah Process menunggu lock maksimal 15 menit; kalau tetap terkunci, status
proses menampilkan "Manifest summary not updated" dan tanggal itu perlu di-rebuild manual. Lock punya masa berlaku
15 menit (diperpanjang tiap tanggal), jadi proses yang mati tidak mengunci selamanya.

## 4. Kecepatan & verifikasi
Data dummy 2026-12-08 (27.188 baris psgdtl, 255 flight): 1 detik per tanggal. Server (34 juta baris) diperkirakan
5–10 detik per tanggal, jadi backfill semua data sekitar 1 jam. Insight 12 tab untuk 1 hari: 0,15 detik total.

Dicek 2026-12-09 terhadap hitungan langsung psgdtl untuk tanggal yang sama: semua baris, flown, infant, paper, WCHR,
IR, staff, non-rev, NOT CLEAR, transit, INVL, EXCH, Jeddah, kupon bukan USED, dan bagasi per PNR
(PNR, berat, PNR & kg belum bayar, dengan pipeline insight lama) **sama persis**. Jumlah flight sama (255) dan
semua `prmkey` ada di `psglst_psgsmr`.

Uji: `go test ./main/process/mnfsmr/...` (perhitungan tanpa DB) dan
`MANIFEST_LIVE=1 go test ./main/flight_data/handlers -run TestLiveManifest -v` (baca DB dari `.env`, hanya membaca).

## 5. Pindah ke server
1. Deploy backend + frontend baru.
2. Backend start → index summary dibuat otomatis.
3. Klik **Build missing dates** di halaman Process (paling bawah), atau lewat CLI:
   `backend.exe mnfsmr -from <tanggal data pertama> -to <kemarin>`. Kalau terhenti (mis. backend restart), klik lagi:
   hanya tanggal yang belum selesai yang dilanjutkan.
4. Setelah itu summary terisi sendiri tiap kali Process jalan. Data yang masih diproses web lama tidak
   memperbarui summary: untuk tanggal itu pakai CLI dengan rentang tanggalnya, sampai web lama dimatikan.
