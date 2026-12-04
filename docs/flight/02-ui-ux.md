# 02. UI / UX

Prinsip utama: **satu halaman, satu filter, dari ringkas ke rinci.** Pengguna mulai dari
gambaran satu hari (Insight), lalu turun ke daftar flight (Aggregates), lalu ke satu flight (panel detail).
Setiap klik di chart mempersempit filter atau membuka flight-nya. Tidak ada halaman terpisah.

## 1. Kerangka halaman

```
┌ Page header ───────────────────────────────────────────────┐
│ [ikon] Flight Data / Revenue                [Insight][Aggregates][Detail] │  ← anchor, hanya kalau >1 modul
│ "For management: ticket results, costs and the routes that need a decision." │
└────────────────────────────────────────────────────────────┘
┌ Filter bar (sticky di bawah header) ───────────────────────┐
│ [All|ID|IU|IW|JT|…] [Charter] [Region ▾] [Origin ▾] [↺]   ‹ [Sat, 31 Oct 2026] › │
└────────────────────────────────────────────────────────────┘
## Insight      ← satu hari, isi berbeda untuk Revenue / Manifest
## Aggregates   ← tabel dengan filter yang sama
## Detail       ← placeholder: "Passenger data not available yet"
```

- Deskripsi Revenue: *"For management: ticket results, costs and the routes that need a decision."*
- Deskripsi Manifest: *"For operations: passengers, load, busy hours and cancellations."*
- Bagian yang tampil mengikuti permit: tanpa `INSIGHT_VIEW` bagian Insight tidak ada. Kalau tidak ada modul yang boleh dilihat, halaman menampilkan "No access".
- Section memakai `scroll-margin`, supaya judulnya tidak tertutup header dan filter yang sticky ketika di-scroll lewat anchor.

### State kosong / error / loading
| Keadaan | Tampilan |
|---|---|
| Opsi filter belum ada data | "No flight data yet". "There is no data matching your role's access." |
| Insight tanpa flight | "No data". "No flights match this filter." |
| Error | ErrorBox dengan pesan backend dan tombol Retry |
| Loading pertama | Loader overlay setinggi ±320px |
| Memuat ulang setelah filter berubah | Data lama tetap tampil dengan opacity 50%, dan indikator "Updating data" muncul di filter bar. Chart **tidak pernah** mencampur data dua periode: data selalu disimpan bersama filter yang menghasilkannya |

## 2. Filter bar

| Kontrol | Perilaku |
|---|---|
| Airline (segmented) | `All` + satu tombol per airline. Klik = tambah/lepas airline (multi). **Double-click = hanya airline ini**. Tooltip berisi nama airline, misalnya "JT · Lion Air" |
| Charter | Khusus Manifest. Toggle "Show charter flights only". Mengaktifkannya juga mengosongkan Region |
| Region ▾ / Origin ▾ | Popover multi-select dengan kotak cari ("Search region..."), opsi "All regions", dan tombol "Show only this one" per baris. Label menampilkan jumlah, misalnya `Region (2)`. Maksimal 60 nilai |
| Reset (↺) | Muncul kalau ada filter airline/region/origin. Mengosongkan ketiganya |
| Tanggal | Tombol ‹ hari sebelumnya, date input, dan › hari berikutnya. Dibatasi `min`..`max` dari filter-options. Labelnya seperti "Sat, 31 Oct 2026" |

- Halaman dibuka di **tanggal terbaru yang ada datanya**, dengan semua filter kosong.
- Filter bar langsung bereaksi, tetapi data baru diambil **350 ms setelah klik terakhir** (debounce), supaya klik beruntun tidak memicu banyak request.
**Mobile (< md):**
- Yang menempel di atas hanya **satu baris**: tombol **Filters** (dengan jumlah filter aktif) dan navigator tanggal (‹ label pendek "Thu 3 Dec" ›) yang mengisi sisa baris. Indikator memuat hanya ikon putar.
- Tombol Filters membuka panel di bawahnya: airline dalam satu baris yang bisa digeser ke samping, lalu Region, Origin, dan Reset (dengan teks "Reset").
- Popover Region/Origin selebar filter bar (tidak keluar layar). "Only this" selalu terlihat di layar sentuh (di mouse tetap muncul saat hover).
- Tinggi tombol 36px untuk area sentuh; di desktop tetap 32px.

- Nama region ditampilkan tanpa awalan `REG ` ("REG Domestic" → "Domestic").
- Nama airline: JT Lion Air, ID Batik Air, IW Wings Air, IU Super Air Jet, OD Batik Air Malaysia, SL Thai Lion Air. Kode lain ditampilkan apa adanya.

## 3. Kalimat konteks di atas Insight
Satu baris kecil yang menjelaskan apa yang sedang dilihat:
> Sat, 31 Oct 2026. Changes on the cards are against the daily average of 1 Oct – 30 Oct (30 days). Excluding OPENCI and charter.

Kalau belum ada hari pembanding: "No earlier days to compare with yet." Untuk charter: "Charter only, excluding OPENCI."

## 4. Interaksi antar bagian (drill-down)

| Klik di… | Hasil |
|---|---|
| Batang Region / Airline / Origin di Insight | Filter halaman = nilai itu saja. Klik lagi pada nilai yang sama = kembali ke semua |
| Rute di Insight | Scroll ke Aggregates, dan tabel di-reset ke: span Day, group Flight, filter rute itu, tanpa search/status/sort. Untuk round trip Revenue, **kedua arah** ikut difilter |
| Baris grup di Aggregates | Route → flight-flight di rute itu. Airline/Region → filter halaman + group Flight. Date → pindah ke tanggal itu, span Day. Aircraft dan Time slot tidak bisa di-drill |
| Baris flight | Membuka side panel detail flight |

Tujuannya: setiap angka bisa dilacak sampai ke flight yang membentuknya.

## 5. Format angka & teks

| Jenis | Format | Contoh |
|---|---|---|
| Angka | en-US, tanpa desimal | `12,345` |
| Desimal | maksimal 2 digit | `1.75` |
| Persen | 1 digit | `82.4%` |
| Uang ringkas (kartu, chart, tabel) | `Rp` + K (≥10 ribu), M (juta), B (miliar), T (triliun). 0–2 digit desimal tergantung besarnya | `Rp5.93T`, `Rp812M`, `-Rp1.2B` |
| Uang penuh (panel detail, CSV) | `Rp` + semua digit | `Rp812,450,000` |
| Tanggal | `31 Oct 2026`. Hari: `Sat, 31 Oct 2026` | |
| Jam | `15:05` dari `time_operating` | |
| Nilai kosong / null | `–` (en dash) | |

> Perhatian: "M" berarti **juta** (million), bukan miliar. Miliar = "B".

## 6. Warna & makna

| Makna | Warna |
|---|---|
| Naik dan bagus / untung | Hijau (emerald) |
| Turun dan jelek / rugi / tiket di bawah biaya | Merah |
| Perubahan netral (metrik yang naik-turunnya tidak bisa dinilai baik/buruk, misalnya jumlah flight, cost) | Abu-abu |
| Seri chart 1, 2, 3 | `viz-1`, `viz-2`, `viz-3`. Warna **menempel ke metriknya**, tidak berpindah ketika metrik lain ditambah atau dilepas |
| Batang utama | Gradien `grad-main`. Batang rugi memakai `grad-loss` |

Warna tidak pernah menjadi satu-satunya penanda. Selalu ada tanda +/−, ikon panah, teks "pts", atau label.

## 7. Komponen

### 7.1 StatTile
Label kecil, angka besar, lalu **Delta vs rata-rata** dalam bentuk badge (`↗ 12.3%` atau `no change`) diikuti teks abu-abu `avg Rp1.2B`. Bisa ditambah satu baris `note`.

### 7.2 Delta: aturan perubahan
| Jenis metrik | Cara menghitung perubahan | Teks |
|---|---|---|
| Jumlah biasa | `(now − before) / |before|` | `+12.3%` |
| Rasio / persen (`points`) | `now − before` | `+2.1 pts` |
| Bisa negatif (`amount`, misalnya Profit/loss) | Selisih nominal | `+Rp120M` |

- Kalau perubahannya < 0.05%, teksnya "no change".
- Kalau pembanding 0 pada metrik jumlah biasa, Delta tidak ditampilkan (persen tak terhingga).
- `good: up | down | (kosong)` menentukan warna. Kosong = netral.

### 7.3 Panel
Kartu berjudul + catatan kecil di bawah judul, yang menjelaskan cara membaca atau aksi kliknya, misalnya "Select a region to filter. Red: ticket below cost".

### 7.4 BarList
Batang horizontal berperingkat, terbesar di atas. Nilai dicetak di samping batang, dengan satu baris detail (misalnya `72% of cost · LF 81.2%`). Bisa diklik kalau `onSelect` ada. Batang merah kalau `loss`. Default 8 baris teratas (`max`), sisanya bisa dibuka dan di-scroll.

### 7.5 Sparkline (di kartu Revenue)
Garis hari-hari dari baseline sampai tanggal yang dipilih (semua hari, tidak dipotong), hari terakhir ditandai. Tanggal awal dan akhir ditulis kecil di bawah garis (`sparkRange`).

### 7.6 Composition
Satu total yang dipecah jadi maksimal 3 bagian (NTA / YQ / YR) dalam satu bar bertumpuk, lengkap dengan nilai dan persen setiap bagian.

### 7.7 TrendChart (di "Trends and comparison")
- Maksimal **3 metrik**, maksimal **2 satuan** (sumbu kiri dan kanan).
- **Metrik utama jadi batang**, sisanya garis. Batang adalah metrik hasil: bukan pembanding (`reference`: cost, cost/hour, seats) dan bukan persen. Yang punya aturan rugi (revenue) didahulukan, supaya batang revenue dibaca terhadap garis biaya.
- Pembanding seperti biaya atau kursi selalu digambar sebagai garis.
- Periode sebelumnya digambar putus-putus dan lebih samar.
- Titik atau batang **merah** pada hari ketika tiket tidak menutup biaya.
- Lebih dari 62 label → batang diganti garis, supaya tidak saling menempel.
- Ada tombol untuk menampilkan data chart sebagai **tabel** (aksesibilitas).
- Di layar lebar (2xl), tabel metrik dan chart dibagi rata (2 kolom), dan chart mengisi tinggi tabel metrik, jadi tidak ada ruang kosong di bawah chart. Di layar lebih kecil keduanya bertumpuk dan chart setinggi 288px.
- Persen yang nilainya berdekatan di-zoom (sumbu tidak mulai dari 0).

### 7.8 HourChart + Heatmap (di "Prime time")
- HourChart: 24 batang (00–23). Label bawah menunjukkan bucket ("Morning 05–10"). Batang merah kalau rugi.
- Heatmap: 7 baris (Mon…Sun) × 5 kolom (Dawn, Morning, Afternoon, Evening, Night). Warna dari palet chart (`GRADIENT.highStart`, merah `GRADIENT.lowStart`), dicampur putih sesuai intensitas. Makin pekat = makin jauh dari nol. Merah = negatif atau rugi. Untuk rasio, warnanya disebar dari nilai terendah ke tertinggi, supaya perbedaan kecil tetap terlihat. Di bawahnya ada **legenda skala** (nilai rendah ▭ nilai tinggi) dan penanda merah.
- Di layar lebar, HourChart ikut setinggi heatmap di sebelahnya. Pilihan metrik ada di barisnya sendiri di bawah judul.
- `LossNote` menjelaskan arti tanda merah.

### 7.9 Histogram
Batang vertikal untuk kelompok yang berurutan (kelompok LF), dengan nilai di atas batang dan persen di tooltip.

### 7.10 Tooltip & aksesibilitas
- Semua chart punya hover tooltip.
- Tombol punya `aria-label`, toggle memakai `aria-pressed`, dan arah sort memakai `aria-sort`.
- Fokus keyboard terlihat (`ring`). Teks perubahan punya `sr-only` "up/down".

## 8. Trends and comparison (dipakai Revenue dan Manifest)

Layout: **tabel metrik di kiri, chart di kanan** di desktop lebar (2xl). Di bawah 2xl bertumpuk dengan **chart di atas** (tujuan), tabel di bawahnya sebagai rincian.

Mobile (di bawah md): tabel hanya menampilkan **kolom periode yang aktif** (Metric | nilai + delta), mengikuti pilihan "Chart period". Mulai md keempat kolom tampil.

### 8.1 Tabel
Setiap baris adalah satu metrik. Kolomnya **Day / Week / 30 days / Month**, dan setiap kolom menampilkan nilai + Delta terhadap periode sebelumnya:

| Kolom | Periode sekarang | Dibanding |
|---|---|---|
| Day | tanggal dipilih | **hari yang sama minggu lalu** (Sabtu vs Sabtu lalu) |
| Week | Senin … tanggal dipilih | Senin lalu … tanggal dipilih − 7 |
| 30 days | tanggal dipilih − 29 … tanggal dipilih (lintas bulan) | 30 hari sebelumnya (− 59 … − 30) |
| Month | tgl 1 … tanggal dipilih | tgl 1 bulan lalu … tanggal yang sama bulan lalu. Kalau bulan lalu lebih pendek, atau tanggal dipilih adalah akhir bulan, dipakai hari terakhir bulan lalu |

Judul kolom menampilkan periodenya, misalnya `1–14 Oct vs 1–14 Sep`. Kalau data belum sejauh itu: "No data to compare yet".

Alasan perbandingan seperti ini: lalu lintas penerbangan punya pola mingguan, jadi membandingkan Sabtu dengan Jumat akan menyesatkan. Membandingkan "sampai hari yang sama" juga lebih adil daripada membandingkan bulan yang belum selesai dengan bulan yang sudah penuh.

### 8.2 Memilih metrik
- Klik **di mana saja pada baris metrik** untuk menambah/melepas (bukan hanya ikon kecil). Baris terpilih: latar putih, garis biru di kiri, kotak centang biru, penanda warna serinya, dan teks tebal. Baris lain menampilkan ikon `+`. Kolom periode yang sedang tampil di chart diberi latar biru muda.
- Di bawah 2xl, di baris chip ada tombol **"+ Add metric"**: daftar centang semua metrik (aturan sama, alasan penolakan tampil di bawah nama metrik), supaya metrik bisa dipilih tanpa scroll ke tabel. Tutup dengan klik di luar atau Escape.
- Di atas chart ada chip **"In chart (n/3)"** berisi metrik terpilih dengan penanda warna; tombol × di chip melepas metrik itu. Minimal satu metrik selalu tetap terpilih (× nonaktif).
- Kalau ditolak, alasannya tampil sebagai tooltip: "Up to 3 metrics" atau "Up to 2 units: left and right axis".
- Jenis rupiah berbeda (total, per jam, per penumpang, laba/rugi, laba/rugi per jam) **tidak bisa digabung**. Memilih yang baru otomatis melepas yang bertentangan.
- Klik judul kolom Day/Week/30 days/Month mengganti tampilan chart.

### 8.3 Chart per tampilan
| Tampilan | Sumbu X | Isi |
|---|---|---|
| Day | 9 hari yang sama (tanggal itu + 8 minggu ke belakang) | Satu titik per minggu, misalnya `Sat 3 Oct` |
| Week | Mon … Sun | Minggu ini, dan minggu lalu kalau dicentang |
| 30 days | 30 tanggal terakhir s.d. tanggal dipilih, misalnya `4 Nov` … `3 Dec` | Satu titik per hari, dan 30 hari sebelumnya kalau dicentang |
| Month | 1 … 31 | Bulan ini, dan bulan lalu kalau dicentang |

Checkbox "Last week" / "Last month" otomatis **aktif kalau hanya satu metrik** yang dipilih, supaya chart tidak terlalu ramai.

## 9. Prime time (dipakai Revenue dan Manifest)
- Periode: 30 hari sampai tanggal dipilih. Catatannya, misalnya: `2 Oct – 31 Oct 2026 (30 days), by departure time, average per day`.
- Pemilih metrik berupa segmented control.
- Kalimat ringkasan: *"Highest passengers: **evening 15–18**, 1,234 per day. Top hours: **06.00, 17.00, 18.00**."*
- **Metrik jumlah dirata-rata per hari**:
  - Chart jam: dibagi jumlah hari.
  - Heatmap: dibagi **berapa kali hari itu muncul** dalam periode (misalnya ada 5 hari Sabtu), karena 30 hari tidak memuat setiap hari dalam jumlah yang sama.
- Rasio dipakai apa adanya. Hitungan (orang, flight, jam) dibulatkan.

## 10. Tabel Aggregates

### 10.1 Toolbar
| Kontrol | Nilai |
|---|---|
| Table range | Day / Week / Month (lihat 01 §8) |
| Group by | Flight, Route, Airline, Region, Aircraft, Time, Date |
| Search | Placeholder "Search JT-706 or SUB-UPG". Debounce 400 ms. Tombol "Clear search" |
| Download CSV | Hanya kalau ada permit DOWNLOAD |
| Chip rute | "Route SUB-UPG and UPG-SUB ×". Muncul kalau tabel difokuskan ke rute dari Insight. Tombol × = "Clear route filter" |
| Status | All / Flown / Cancelled / OPENCI. Di tabel yang dikelompokkan opsi OPENCI hilang, karena OPENCI tidak ikut dijumlahkan |
| Columns | Compact / Full |
| Sort by + arah | Kolom yang terlihat |

Mengganti filter, search, atau grup → kembali ke halaman 1.

### 10.2 Ringkasan total di atas tabel
Judul: "Totals of all pages, excluding OPENCI". Isinya maksimal **10 kartu utama** dengan urutan prioritas:
`Flights flown, Profitable flights, Passengers, Load factor, Break-even LF, Ticket revenue, Revenue / hour, Cost, Cost / hour, Profit / loss, Empty seats, Passengers / flight, Flight hours, Cancelled, Cancelled (%)`
(hanya yang ada di format). Sisanya tampil sebagai baris kecil di mode Full.

### 10.3 Mode Compact vs Full
- **Compact** hanya menampilkan kolom: Date, Time, Route, Status, Aircraft, Flights, Passengers, Load factor, Ticket revenue, Revenue/hour, Cost/hour, Profit/loss. Manifest juga menampilkan Cancelled, Empty seats, Seats. Kolom yang sedang di-sort tetap tampil.
- **Full** menampilkan semua kolom dari format.
- Format yang tidak punya kolom-kolom compact ditampilkan apa adanya.

### 10.4 Baris kedua dalam sel
Supaya tabel tetap ramping, beberapa kolom menampilkan kolom pasangannya sebagai baris kecil kedua. Baris kedua ini juga bisa di-sort dari header kecil di bawah judul kolom:

| Kolom | Baris kedua |
|---|---|
| Flights flown | `x% profitable` |
| Cancelled | `% cancel` |
| Load factor | `break-even x%` |
| Passengers | `x / flight` |
| Profit / loss | `Rp… / flight` |
| Revenue / passenger | `cost Rp…` |

### 10.5 Bar & warna dalam sel
- **Load factor**: bar kecil, dengan garis tegak di posisi **break-even LF** (kalau ≤ 100%). Bar merah kalau LF < break-even atau flight rugi.
- **Profit / loss**: hijau/merah, dengan bar yang panjangnya sebanding dengan |nilai| terbesar di halaman.
- **Revenue / hour**: merah kalau di bawah Cost / hour (kecuali OPENCI).
- Di tabel grup, kolom yang sedang di-sort mendapat bar peringkat.

### 10.6 Layout
- Desktop (≥ lg): tabel dengan kolom pertama sticky. Untuk flight, kolom pertama berisi "JT-706"; untuk grup, nama grupnya.
- Mobile: daftar kartu. Judul kartu berisi identitas flight (tanggal, jam, airline-nomor, asal, rute, status), jadi field itu tidak diulang di isi kartu.
- Footer: jumlah baris (misalnya "1,204 operating flights" atau "86 routes") dan pager `‹ 1 / 61 ›`.

### 10.7 Side panel flight
Judul: `JT-706 · SUB-UPG`. Subjudul: waktu berangkat. Isinya semua kolom format dengan nilai penuh (tidak disingkat), lalu **"Marketing flights (n)"** yang berisi daftar nomor marketing beserta status, penumpang, dan revenue masing-masing.
