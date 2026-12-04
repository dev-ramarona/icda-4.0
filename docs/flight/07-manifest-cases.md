# 07. Manifest: insight per kasus

**Pengguna:** pemeriksa manifest (infant, paper ticket, bagasi, dll.) dan manifest admin.
**Pertanyaan yang dijawab:** berapa kasus dalam periode ini, di mana terjadinya, dan baris mana yang perlu dicek.

Halaman: `/private/flight/manifest`, satu dari tiga halaman Flight data (**Revenue | Manifest | Cargo**).
Detail penumpang manifest juga ada di halaman ini. Halaman Revenue sekarang hanya berisi format revenue.

Aturan:
- **Tanpa uang.** Harga EBT tidak diambil.
- **Tanpa baseline.** Halaman ini fokus ke kasus dalam rentang tanggal, berakhir di tanggal terakhir data detail:
  default 30 hari (maks 31), Overview default 7 hari, **Baggage default 3 hari, maks 7 hari** (membaca semua penumpang flown).
- Filter: rentang tanggal, airline, dan origin. Filter region dari role ikut berlaku.

## 1. Tab mengikuti format role
Tab yang tampil = format manifest yang dipegang role user. Filter baris format juga dipasang di query,
jadi user Infant tidak bisa melihat angka penumpang non-infant.

| Tab | Dibuka oleh format | Sumber | Kasus |
|---|---|---|---|
| Overview | `...:DETAIL:ALL` | `psglst_psgsmr` (penerbangan fisik) | flight & penumpang flown, LF, cancel, penumpang melebihi kursi |
| Infant | `INFANT` | `psglst_psgdtl` `isitif=INF` | ditandai: umur ≥ 2 tahun saat terbang (dari tanggal lahir di `paxsif`), tanpa tiket infant (`tktnif`) |
| Paper ticket | `PAPER` | `codels` mengandung `TKT` | per kantor penerbit (`hmeloc`), agen (`agtdie`) |
| Baggage & EBT | `BAGGAGE` / `SURCHARGE` | semua penumpang flown, dihitung **per PNR** | ditandai: berat > jatah gratis + bagasi berbayar |
| Wheelchair | `WCHR` | `isitwc=WCHR` | |
| Irregularity | `IR` | `isitir=IR` | per kode IR (`codeir`) |
| Staff & non-rev | `CREW` | `isitnr` STAFF / NONREV | |
| Data check | `ERROR` | `mnfest=NOT CLEAR` | alasan dari `noterr` |

Akses: `PMT:FLIGHT:MANIFEST:DETAIL:VIEW` (lihat). Download daftar kasus butuh `PMT:FLIGHT:MANIFEST:DETAIL:DOWNLOAD`.
Tidak ada permit baru.

## 2. Isi setiap tab
1. **Kartu angka.** Angka "perlu dicek" ditampilkan merah kalau lebih dari 0. "Per 100 passengers" dibagi
   penumpang flown (PDC) di `psglst_psgsmr` dengan filter yang sama.
2. **Tren harian.** Batang per hari. Kasus yang perlu dicek berwarna merah: bertumpuk kalau satuannya sama,
   atau garis merah di sumbu kanan (Overview: flight cancel, Baggage: PNR yang tidak bayar).
3. **Sebaran** (dua panel bertab): rute, bandara asal/tujuan, airline, dan kunci khusus tab
   (status tiket infant, kantor penerbit, kode IR, alasan NOT CLEAR). Klik bandara/airline = filter.
4. **Daftar kasus** (read-only, maksimal 500 baris di layar). Yang perlu dicek tampil paling atas.
   Download CSV berisi semua baris.

## 3. Bagasi: kenapa per PNR
`qtotbt`, `wtotbt`, `ftotbt`, `ptotbt` di data lama adalah **total per PNR per flight** yang diulang di setiap
penumpang PNR itu. Dicek 2026-12-04: dari 642 PNR berpenumpang lebih dari satu, 100% nilainya sama dalam satu PNR
dan sama dengan jumlah `wghtbt` penumpangnya. Karena itu backend mengelompokkan per
(tanggal, airline, nomor flight, asal, PNR) lalu mengambil nilai total **sekali** (`$max`).

- Jatah gratis = `ftotbt`, berbayar = `ptotbt`, berat = `wtotbt`, koli = `qtotbt`.
- Tidak bayar = `wtotbt − (ftotbt + ptotbt)` > 0.
- EBT = EMD dengan `gpcdae = "BG"`: jumlah dan berat (`wgbgae`), tanpa harga (`fareae`).

## 4. Performa
Saat backend start, index berikut dibuat di `psglst_psgdtl` (di belakang, sekali): `{isitif, datefl}`,
`{isitwc, datefl}`, `{isitir, datefl}`, `{isitnr, datefl}`, `{mnfest, datefl}`, `{codels, datefl}`.
Ini hanya menambah index: struktur data dan web lama tidak berubah.
Kasus jarang dibaca ke memori (batas 200.000 baris per permintaan). Kalau lebih, user diminta memperkecil rentang.
Query memakai index kasus (hint); kalau index belum ada, query diulang tanpa hint.

**Paper ticket:** `codels` berisi daftar kode yang digabung (`F|CM|TKT`, `M|WB|ET|ETI`), dan TKT bisa di posisi mana saja.
Regex langsung membaca seluruh index: di 34 juta baris itu lewat 1 menit. Karena itu backend mengambil dulu
nilai `codels` unik (DISTINCT_SCAN, hanya ribuan key), menyaring yang mengandung TKT di Go, lalu mencari dengan `$in`.
Di data dummy (30 hari) waktunya turun dari 2,7 detik menjadi 151 ms.

**Baggage:** dikelompokkan per PNR lalu semua hitungan (total, per hari, sebaran, kasus) dilakukan di Mongo dengan
`$facet`, jadi yang dikirim ke backend hanya hasil ringkas, bukan ratusan ribu PNR.
Data dummy, 7 hari (~126 ribu penumpang): 2,1 detik. Download menampilkan maksimal 20.000 kasus terbesar.

## 5. Menyusul
Status pemeriksaan per kasus (Open / Follow up / Clear + catatan), update di layar, dan upload sekaligus.
Status akan disimpan di koleksi baru, bukan di `psglst_psgdtl`.
