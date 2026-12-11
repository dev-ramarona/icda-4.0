# 07. Manifest: insight per kasus

**Pengguna:** pemeriksa manifest (ticket, infant, paper ticket, bagasi, seat assignment, Jeddah, dll.) dan manifest admin.
**Pertanyaan yang dijawab:** berapa kasus dalam periode ini, di mana terjadinya, flight mana yang perlu dicek, dan penumpang siapa.

Halaman: `/private/flight/manifest`, satu dari tiga halaman Flight data (**Revenue | Manifest | Cargo**).
Detail penumpang manifest juga ada di halaman ini. Halaman Revenue hanya berisi format revenue.

Aturan:
- **Tanpa uang.** Harga EBT tidak diambil.
- **Tanpa baseline.** Fokus ke kasus dalam rentang tanggal, berakhir di tanggal terakhir data detail.
  Pilih satu tanggal (akhir) + periode: Day, 7 days, 30 days, Month (bulan kalender), All (sejak data pertama,
  mis. untuk kasus lama yang belum Clear). Default periode 30 hari (Ticket, Baggage, Surcharge, Seat assignment,
  Booked vs flown, Overview: 7 hari). Overview membaca data penumpang mentah: maksimal 31 hari, tanpa All.
  Tab lain membaca summary per flight, jadi boleh rentang panjang. Tren > 62 hari ditampilkan per minggu.
- Filter: filter bar yang sama dengan Revenue (airline, origin; tanpa region), menempel saat scroll.
  Pilihan airline/origin dari summary per flight. Filter role ikut berlaku.

## 1. Tab mengikuti format role
Setiap format manifest punya tab insight sendiri. Tab yang tampil = format yang dipegang role user.

| Tab | Format | Kasus (penumpang flown, kecuali disebut lain) | Perlu dicek (merah) |
|---|---|---|---|
| Overview | `ALL` | `psglst_psgsmr`: flight & penumpang flown, LF, cancel | cancel, penumpang melebihi kursi |
| Ticket | `TICKET` | status kupon VCR (`statvc`), INVL / EXCH (`isitiv`), transit (`isittx=TX`) | flown tanpa tiket, kupon bukan USED |
| Infant | `INFANT` | `isitif=INF`, status tiket infant | umur ≥ 2 tahun saat terbang, tanpa tiket infant |
| Paper ticket | `PAPER` | `codels` berisi `TKT`, per kantor & agen penerbit | |
| Baggage & EBT | `BAGGAGE` | bagasi **per PNR**, EBT (`gpcdae=BG`) | PNR lebih dari jatah gratis + bayar |
| Surcharge | `SURCHARGE` | kelebihan bagasi di atas jatah gratis (kg & PNR), yang sudah dibayar | kelebihan yang belum dibayar |
| Seat assignment | `SEATASSIGN` | aturan `status_sa` (charter, seat free, wide body, STCR, EMD SA, book cabin, print history) | UNCLEAR |
| Wheelchair | `WCHR` | `isitwc=WCHR`, per bandara tujuan | |
| Irregularity | `IR` | `isitir=IR`, per kode IR | |
| Staff & non-rev | `CREW` | `isitnr` STAFF / NONREV | |
| Jeddah | `JEDDAH` | rute VCR (`routvf`) lewat JED, per tour code, infant | tanpa tour code |
| Booked vs flown | `PALL` | booked bisnis C (`bookdc`) & ekonomi Y (`bookdy`) vs flown | penumpang tidak flown (`isitfl≠F`) |
| Data check | `ERROR` | `mnfest=NOT CLEAR` (semua baris), alasan dari `noterr` | semua |

Akses: `PMT:FLIGHT:MANIFEST:DETAIL:VIEW` (lihat), download daftar butuh `PMT:FLIGHT:MANIFEST:DETAIL:DOWNLOAD`.
Tidak ada permit baru.

**Filter format & role.** Summary menghitung kasus tab itu saja, jadi filter format yang mendefinisikan tab
(mis. `isitif in INF` di format Infant) sudah terpenuhi. Filter role/format lain hanya boleh memakai field kunci
flight (`airlfl`, `depart`, `provnc`, `routfl`, `flnbfl`, `airtyp`, `seatcn`, `datefl`, `mnthfl`, `ndayfl`, `timefl`, `prmkey`).
Filter di field lain ditolak (403) dengan pesan supaya admin memperbaiki role/format, bukan diabaikan diam-diam.

## 2. Sumber: summary per flight
Semua tab kecuali Overview membaca **`mnfest_mnfsmr`** (satu dokumen per flight per hari), bukan jutaan baris
`psglst_psgdtl`. Cara membangun dan field-nya: [08-manifest-summary.md](08-manifest-summary.md).
Akibatnya semua tab cepat untuk 31 hari, termasuk Baggage (sebelumnya dibatasi 7 hari).

- Di bawah periode tampil **"Data as of …"** = waktu rebuild summary terbaru di rentang itu.
- Kalau ada tanggal di rentang yang summary-nya belum dibangun, tampil peringatan kuning berisi tanggalnya.
  Rebuild di Process › Passenger list › Manifest summary.

## 3. Isi setiap tab
1. **Kartu angka.** "Perlu dicek" merah kalau lebih dari 0. "Per 100 passengers" dibagi penumpang flown di summary
   dengan filter yang sama.
2. **Tren harian.** Batang per hari. Yang perlu dicek merah: bertumpuk kalau bagian dari nilai yang sama,
   atau garis merah di sumbu kanan (Overview, Baggage, Surcharge, Booked vs flown).
3. **Sebaran** (dua panel bertab): daftar khusus tab (status kupon, status tiket infant, kantor/agen, kode IR,
   tour code, alasan seat/NOT CLEAR), lalu rute, departure, airline. Klik departure/airline = filter.
4. **Daftar flight** yang punya kasus. Yang perlu dicek tampil paling atas. Maksimal 500 baris di layar,
   download CSV berisi semua flight.
5. **Klik flight = daftar penumpangnya** di panel bawah tabel (baris terpilih ditandai biru). Dibaca langsung dari
   `psglst_psgdtl` lewat index flight, jadi selalu data terbaru. Yang perlu dicek tampil paling atas.
   Baggage & Surcharge ditampilkan per PNR.

## 4. Bagasi: kenapa per PNR
`qtotbt`, `wtotbt`, `ftotbt`, `ptotbt` di data lama adalah **total per PNR per flight** yang diulang di setiap
penumpang PNR itu. Dicek 2026-12-04: dari 642 PNR berpenumpang lebih dari satu, 100% nilainya sama dalam satu PNR
dan sama dengan jumlah `wghtbt` penumpangnya. Karena itu summary mengelompokkan per PNR di dalam flight dan
mengambil nilai total **sekali** (maksimum).

- Jatah gratis = `ftotbt`, berbayar = `ptotbt`, berat = `wtotbt`, koli = `qtotbt`.
- Kelebihan (surcharge) = `wtotbt − ftotbt` > 0.
- Tidak bayar = `wtotbt − (ftotbt + ptotbt)` > 0.
- EBT = EMD dengan `gpcdae = "BG"`: jumlah dan berat (`wgbgae`), tanpa harga (`fareae`).
- Nilai rupiah surcharge belum ada: rumus kolom "Surcharge bag" lama tidak ikut di kode yang dikirim.

## 5. Pemeriksaan kasus
Tab Surcharge: kupon **Suspect** (berat bagasi penumpang > koli × 32 kg) diperiksa per kupon (NC / P / C),
admin mengisi kolom sheet, station mengirim settlement + bukti. Lihat [09-manifest-check.md](09-manifest-check.md).
Tab lain menyusul dengan alur yang sama.
