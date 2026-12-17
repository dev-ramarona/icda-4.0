# 03. Revenue Insight

**Pengguna:** manajemen. **Pertanyaan yang dijawab:** berapa hasil tiket hari ini, apakah menutup biaya,
rute mana yang untung atau rugi, dan kapan (jam/hari) revenue terbaik.

Aturan sub page: membaca field uang, **charter tidak ikut**, OPENCI tidak ikut.

## 1. Pemilih laporan

Segmented control **Report**: `Ticket | Cargo | Ancillary | Q`.

Setiap jenis revenue punya laporan sendiri dan **tidak pernah dijumlahkan** satu sama lain.
Ticket revenue hanya berisi NTA + YQ + YR. Cargo, Ancillary, dan Q bukan bagian dari ticket revenue,
dan profit/loss hanya dihitung dari ticket revenue dikurangi biaya.

## 2. Laporan Ticket

Urutan bagian mengikuti pertanyaan manajemen: **konteks → kartu → Routes | Region & Airline → Trends → Prime time**.

Routes dan Region & Airline adalah **2 panel bertab** berdampingan (`TabbedList`): Routes = tab `Biggest loss (n) | Most profitable (n)`, Region & Airline = tab `Region (n) | Airline (n)`. Kedua panel sama tinggi; tinggi panel = tab terpanjang (semua tab ditumpuk di satu sel grid, yang tidak aktif disembunyikan), jadi tidak melompat saat ganti tab dan tidak ada lubang kosong walau jumlah barisnya berbeda. Lebih dari 30rem di-scroll di dalam panel. Semua baris tampil (tanpa "Show all").

Konteks di atas berupa chip: tanggal, dasar pembanding (`vs daily average {dari} – {sampai} ({n} days)`), dan `{n} flown · {n} cancelled ({%})`. Di bawahnya ada catatan kecil: "Excluding OPENCI, cancelled and charter flights."

### 2.1 Kartu Ticket revenue
```
Ticket revenue (NTA + YQ + YR)
Rp5.93B                      ← angka besar
[↗ 8.2%]  avg Rp5.48B        ← Delta vs rata-rata harian 30 hari, good = up
~~~~~~~~~~~~~~~~~~~~~~~~●    ← Sparkline 30 hari + hari dipilih
3 Nov                  3 Dec ← rentang sparkline
[NTA ███████████|YQ ███|YR █] ← Composition NTA / YQ / YR, nilai + persen
```

### 2.2 Grid kartu
Delapan kartu dalam **satu grid** (4 kolom di desktop = 2 baris, 2 kolom di tablet, 1 di HP), semuanya dibandingkan dengan rata-rata harian baseline. Setiap kartu punya angka pendukung kecil di bawah sparkline, supaya tinggi kartu sebaris setara dan tidak ada ruang kosong.

| Label | Rumus | Delta | Good | Angka pendukung |
|---|---|---|---|---|
| Ticket revenue | NTA + YQ + YR | % | up | Composition NTA / YQ / YR |
| Operating cost | Σcost | % | netral | Cost per flight hour, Flight hours |
| Profit / loss | revenue − cost | nominal Rp | up | Per flight, Per flight hour |
| Ticket vs cost | revenue ÷ cost | pts | up | Ticket per flight hour, Cost per flight hour |
| Load factor | flown_passengers ÷ seats | pts | up | Passengers, Seats. Status: On target / Near target / Below target |
| Passengers per flight | passengers ÷ flights | % | up | Total passengers, Seats per flight |
| Ticket per passenger | revenue ÷ passengers | % | up | Cost per passenger, Profit per passenger |
| Flights flown | Σflights (flown) | % | netral | Cancelled (jumlah + %), Hours per flight |

"Ticket per flight hour" tidak lagi jadi kartu sendiri: isinya sama dengan "Ticket vs cost" (apakah tiket menutup biaya), jadi dipindah ke angka pendukung kartu itu.

Kargo (kalau ada) tampil sebagai grid 2 kartu terpisah dengan judul "Cargo (separate from ticket revenue, never added to it)": Cargo revenue dan Chargeable weight (kg). Tidak ada cargo per flight / per flight hour. Kalau user punya akses Cargo, di sebelah judul ada link **"Open cargo page →"** ke halaman Cargo (`06-cargo.md`) dengan tanggal & filter yang sama.

Tidak ada "Cargo share" (kargo ÷ (tiket + kargo)) dan "Profit incl. cargo" (tiket − cost + kargo): keduanya menjumlahkan uang kargo dengan uang tiket, dan itu tidak boleh.

Biaya diberi warna netral, karena biaya naik bisa berarti flight bertambah, bukan otomatis buruk.

### 2.3 Trends and comparison
Metrik yang tersedia, dengan satuan dalam kurung:
- Ticket revenue (total, sum, loss rule)
- Cost (total, reference)
- Profit / loss (profit, signed)
- Revenue per hour (rate, loss rule)
- Cost per hour (rate, reference, good = down)
- Profit / loss per hour (profit_rate, signed)
- Revenue per passenger (fare)
- Load factor (percent)
- Passengers (people)
- Passengers per flight (per_flight)
- Flights (flight)
- Cargo revenue (cargo_total), Chargeable weight (kg). Tidak ada cargo per hour / per flight

**Satu chart, sumbu kiri & kanan.** Maks 3 metrik dan 2 satuan. Persen (Load factor) selalu di kanan; selain itu satuan pertama di kiri. Memilih satuan ketiga tidak ditolak: satuan yang paling lama dipilih dilepas tanpa pesan (mis. Revenue/hr + Cost/hr + LF, lalu klik Flights = Flights kiri + LF kanan). Uang tiket dan uang kargo (skala beda) tidak satu sumbu: memilih yang satu melepas yang lain. Tanpa sumbu kanan, chart diberi ruang kanan supaya titik terakhir tidak terpotong.

**Skala sumbu** (`ui/revenue/axis.ts`, seperti Excel / Google Sheets):
- ruang 10% di atas dan bawah data, ujung dibulatkan ke kelipatan 1 / 2 / 2.5 / 5 (persen: 1 / 2 / 5);
- rentang minimal 40% dari nilai terbesar (10% terlalu "spike"), supaya perubahan kecil tidak tampak melonjak;
- data positif semua: sumbu tidak dari 0 (kecuali perlu) dan tidak pernah di bawah 0; persen maks 100%;
- kiri dan kanan memakai jumlah garis bantu yang sama (4–6), jadi tiap garis horizontal punya angka di kiri dan kanan;
- ada nilai minus: kedua sumbu memuat 0 dan garis 0 kiri-kanan sejajar;
- batang mulai dari dasar sumbu.

**Tata letak:** di layar 2xl chart mengisi tinggi tabel metrik di sebelahnya (minimal setinggi chart biasa), tanpa ruang kosong di bawah. Periode kosong di **awal** chart (mis. join flight belum ada) disembunyikan; yang kosong di tengah tetap tampil.

**Periode chart** (tabel tetap membandingkan periode berjalan vs sebelumnya):

| Tab | Titik |
|---|---|
| Day | Hari yang sama tiap minggu (9 minggu) |
| Weekly | Satu titik per minggu Senin–Minggu, 12 minggu |
| 30 days | Per hari, opsi garis 30 hari sebelumnya |
| Monthly | Satu titik per bulan, 12 bulan |

Weekly / Monthly dimuat saat tab dibuka: `GET /flight/revenue-trend` / `/flight/cargo-trend` `?period=week|month&date&airline&region&departure` (permit Insight). Minggu / bulan berjalan ditandai `*` dan dipudarkan (s.d. tanggal dipilih).

**Pilihan awal: Revenue per hour + Cost per hour + Load factor.** Batang revenue per jam dibaca terhadap garis biaya per jam di chart yang sama. Hari ketika batang di bawah garis diberi warna merah (rugi). Load factor di sumbu kanan.

### 2.3a Data Join Flight belum masuk
Sebelum Join Flight satu tanggal di-upload, flight yang dioperasikan bersama masih dihitung terpisah: flight, flight hour dan cost terlalu tinggi. Tanggal **setelah tanggal join terakhir** (`apndix_fljoin`) dianggap belum siap:
- tanggal default halaman Revenue / Cargo = tanggal join terakhir (`ready` di `revenue-options` / `cargo-options`);
- tidak ikut rata-rata 30 hari (`baseline_days` = hari siap saja), sparkline dan Trends / Weekly / Monthly; tanggal dipilih sendiri tetap tampil;
- kalau dipilih manual: peringatan kuning + tombol **Upload join flight** (role yang boleh upload).
Celah lama di tengah data tidak dibuang. Tanpa data join sama sekali, semua tanggal dianggap siap. Kode: `handler_flight_join.go`.

"Loss rule" (`isLoss`) = `cost > 0` dan `revenue − cost < 0`. Tes yang sama dipakai untuk total maupun per jam, karena keduanya dibagi dengan jam yang sama.

### 2.4 Prime time
Metrik: Passengers, Flights, Load factor, Ticket revenue, Revenue per hour, Profit / loss per hour. Jam atau slot yang rugi berwarna merah.

### 2.5 Region & Airline (BarList)
- Diurutkan berdasarkan ticket revenue, terbesar dulu. Grup tanpa revenue disembunyikan.
- Nilai yang dicetak: `Rp…`. Detailnya: `{revenue ÷ cost}% of cost · LF {x}%`.
- **Merah** kalau ticket < cost.
- Klik → filter halaman ke region/airline itu.
- Catatan panel: "Select one to filter the page. Red: ticket below cost".

### 2.6 Most profitable routes / Biggest loss routes
- Pilihan **Round trip | One way** di header panel (default Round trip, disimpan di URL `rd=ow` tanpa memuat ulang data).
- **Round trip**: `SUB-UPG` + `UPG-SUB` → `SUB ⇄ UPG`. Flights, passengers, seats, revenue, dan cost dijumlahkan.
  - Alasan: tiket pulang-pergi sering dibukukan di satu leg, jadi kalau dilihat per arah, satu sisi bisa tampak jauh lebih bagus atau jelek dari kondisi rutenya.
- **One way**: tiap arah sendiri, `SUB → UPG` dan `UPG → SUB`; klik membuka Aggregates arah itu saja. Rute multi-leg tetap apa adanya di kedua mode.
- Yang diambil hanya pair dengan flight > 0 **dan** revenue > 0. Tanpa revenue, selisihnya hanya mencerminkan data yang belum lengkap.
- Diurutkan berdasarkan margin (revenue − cost). Tampil sebagai **BarList** (panjang batang = margin) di panel "Routes".
  - Tab **Biggest loss** (aktif pertama): margin < 0, dari yang paling rugi.
  - Tab **Most profitable**: margin > 0, terbesar dulu.
- Setiap baris berisi:
  ```
  SUB ⇄ UPG                         +Rp120M   ← hijau / merah
  ██████████████████
  +Rp20M / flight · 6 flights · LF 86.3% · ticket Rp540M vs cost Rp420M
  ```
  Angka per flight ditulis supaya rute dengan banyak flight tidak otomatis selalu di atas.
- Kosong: "No loss-making routes on this date" / "No profitable routes on this date".
- Klik → Aggregates difilter ke **kedua arah** rute itu ("Select a route to see its flights").

## 3. Laporan Cargo / Ancillary / Q

> **Cargo** sekarang punya halaman sendiri: lihat [06-cargo.md](06-cargo.md) (spesifikasi di sana menggantikan bagian ini untuk Cargo). **Ancillary dan Q** belum dibuat: datanya masih diverifikasi.

Strukturnya sama untuk ketiganya. Yang berbeda hanya field-nya: `cargo`, `ancillary`, atau `q`.

| Bagian | Isi |
|---|---|
| Kartu utama | "Total Cargo", angka besar, Delta vs rata-rata, dan Sparkline. Ada catatan di bawahnya |
| Catatan Cargo | "Cargo of every marketing number on a flown operating flight, added up." |
| Catatan Ancillary / Q | "Not part of ticket revenue." |
| StatTile 1 | **Per flight** = total ÷ flights |
| StatTile 2 | Cargo: **Per flight hour** = total ÷ hours. Ancillary/Q: **Per passenger** = total ÷ passengers |
| Trends | `{Nama}`, `{Nama} per flight`, Load factor, Passengers, Passengers per flight, Flights. Pilihan awal: total |
| Prime time | `{Nama}`, `{Nama} per flight`, Flights |
| Region / Airline | BarList dari nilai terbesar. Detail: `{x}% of total · {n} flights`. Klik → filter |
| Top routes | Per arah (tidak digabung round trip), maksimal 20 (6 tampil dulu). Klik → Aggregates rute itu |

Cargo pada flight CANCEL = 0.

## 4. Aggregates di Revenue
- Kolom ditentukan oleh format role. Kolom yang paling berguna di sini adalah Flights, Profitable flights, Load factor (+ break-even), Revenue/hour vs Cost/hour, Profit/loss (+ per flight).
- Sort default di tabel grup: **Ticket revenue terbesar**.
- Contoh alur kerja: Group by **Route**, sort berdasarkan **Profit / loss** naik → rute paling rugi ada di atas → klik rute → daftar flight-nya → klik flight → panel detail beserta flight marketing-nya.

### 4.1 Join flight: Joined / By marketing flight (pivot)

Grup **Flight** menyatukan flight yang punya Join Flight menjadi satu penerbangan fisik. Pilihan **Join flights**:

- **Joined** (default): satu baris per penerbangan, tanda `+N join`; tombol ▸ membuka rincian per flight marketing
  tepat di bawahnya.
- **By marketing flight** (URL `vw=mk`): baris per flight marketing lalu baris **Total** penerbangan, seperti
  pivot Excel. Download CSV ikut mode ini (kolom `Row` = Marketing / Total / Flight dan `Marketing flight`).

Angka per flight marketing (backend `marketingRows`, porsi dari penerbangan fisik, menjumlah ke total):
pax, revenue, fare & tax = angka marketing itu; LF = pax marketing ÷ seat penerbangan; rev/hour = revenue
marketing ÷ jam terbang; cost dibagi menurut porsi pax (cost/hour, profit, coverage ikut); cargo per primary key
marketing. Seat & flight hour hanya di baris total. Flight cancel tidak dirinci.

### 4.2 Pintas Join Flight / Charter

Header halaman Revenue menampilkan tombol **Join flight** dan **Charter** untuk user yang boleh upload tabel itu
(permit CREATE + UPDATE, lihat [10-join-charter.md](10-join-charter.md)). Tombol membuka
`/private/master/<tabel>?upload=1` dengan panel Upload CSV langsung terbuka.

## 5. Insight yang bisa dibaca dari halaman ini

| Pertanyaan | Dilihat dari |
|---|---|
| Hari ini lebih baik dari biasanya? | Delta kartu utama dan Profit/loss vs rata-rata 30 hari |
| Hari ini lebih baik dari Sabtu lalu / minggu lalu / bulan lalu? | Tabel Trends kolom Day / Week / Month |
| Kenapa rugi: harga atau isi pesawat? | Bandingkan **LF vs Break-even LF**. Kalau LF < BE, masalahnya isi pesawat. Kalau BE > 100%, masalahnya harga (penuh pun tetap rugi) |
| Biaya naik karena apa? | Cost/hour (tarif) vs Flight hours (volume) |
| Rute mana yang perlu keputusan? | Biggest loss routes (round trip) |
| Jam/hari mana yang paling menghasilkan? | Prime time dengan metrik Revenue per hour atau Profit/loss per hour |
| Airline/region mana yang tiketnya di bawah biaya? | Batang merah di Region/Airline |
| Komposisi tiket berubah? | Composition NTA/YQ/YR |

## 6. Detail penumpang ikut filter bar
Filter bar atas (airline, region, origin; multi) juga berlaku di Passenger detail Revenue / Manifest: tabel, download CSV dan jumlah per format. Parameter backend `page_airline`, `page_region` (field `provnc`), `page_departure` (daftar koma) di `/flight/details`, `/flight/details/download`, `/flight/detail-format-counts`. Filter detail sendiri (airline, flight, route, ...) tetap ada dan berlaku bersamaan. Ganti filter atas = detail kembali ke halaman 1; di bawah form detail tertulis filter bar yang ikut berlaku.
