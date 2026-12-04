# 01. Data & Logic

## 1. Sumber data: `flight_aggregate`

Isinya satu dokumen per **flight marketing**. Field yang dipakai:

| Field | Contoh | Keterangan |
|---|---|---|
| `airline_operating` | `JT` | Kode airline operating |
| `flight_number_operating` | `706` | Nomor operating |
| `flight_number_marketing` | `706`, `7706` | Nomor marketing. Baris yang `flight_number_marketing == flight_number_operating` disebut **baris operating** |
| `departure` | `SUB` | Bandara asal |
| `date_operating` | `261031` | Tanggal, int `YYMMDD` |
| `time_operating` | `2610311505` | Waktu berangkat, int `YYMMDDHHMM`. Jam = `floor((time % 10000) / 100)` |
| `day_operating` | `Sat` | Nama hari: Mon, Tue, … Sun |
| `time_bucket_operating` | `Evening` | Dawn 00–04, Morning 05–10, Afternoon 11–14, Evening 15–18, Night 19–23 |
| `route_operating` | `SUB-UPG` | Rute operating |
| `region` | `REG Domestic` | Region. `REG Charter` = charter |
| `flight_status` | `CANCEL` / `OPENCI` / lainnya | Selain dua status itu, flight dianggap terbang |
| `remark` | | Catatan |
| `aircraft_type`, `seat_configuration`, `total_seat_configuration` | `B739`, `C12Y201`, `213` | Pesawat dan kursinya |
| `flight_hour` | `1.5` | Jam terbang (desimal) |
| `cost_per_hour` | | Biaya per jam terbang |
| `total_passenger` | | Penumpang di nomor marketing ini |
| `total_fare_nta`, `total_taxes_yq`, `total_taxes_yr` | | Komponen tiket |
| `total_revenue` | | Ticket revenue = NTA + YQ + YR |
| `total_fare_ancillary`, `total_fare_q`, `cargo_revenue` | | Revenue lain, dilaporkan terpisah |

Mata uang semua nominal adalah Rupiah.

## 2. Menggabungkan marketing jadi operating

Ini adalah inti logikanya. Semua angka di insight maupun tabel melewati pipeline ini dengan urutan:
`match baris` → `group` → `addFields` dasar → `match operating` → `addFields` rasio.

### 2.1 Match baris (sebelum group)
Hanya field yang nilainya **sama untuk semua marketing** dari satu flight operating yang boleh dipakai di sini:
- `date_operating` antara `from` dan `to`
- `airline_operating` ∈ filter airline
- `departure` ∈ filter bandara asal

### 2.2 Group
Kunci group: `{airline_operating, flight_number_operating, departure, date_operating}`.

| Hasil | Aturan |
|---|---|
| `flight_numbers` | Kumpulan (set) dari `flight_number_marketing` |
| `total_passenger` | **SUM** dari semua marketing |
| `total_fare_nta`, `total_taxes_yq`, `total_taxes_yr`, `total_revenue`, `total_fare_ancillary`, `total_fare_q`, `cargo_revenue` | **SUM** (khusus Revenue) |
| `aircraft_type`, `seat_configuration`, `total_seat_configuration`, `flight_hour`, `flight_status`, `region`, `route_operating`, `time_operating`, `time_bucket_operating`, `day_operating`, `remark`, `cost_per_hour` | **Diambil dari baris operating**: `max(cond(isOperating, field, null))`. `max` mengabaikan null, jadi hasilnya adalah nilai dari baris operating |

Kenapa begitu: penumpang dan uang tersebar di beberapa nomor marketing, sedangkan kursi, jam dan biaya hanya ada satu per pesawat. Kalau kursi atau biaya ikut dijumlahkan, nilainya akan berlipat ganda.

### 2.3 Field dasar (setelah group)
```
month_operating          = floor(date_operating / 100)          // 2610
flight_number_marketing  = jumlah nomor marketing               // "Marketing count"
flown        = status ∈ {CANCEL, OPENCI} ? 0 : 1
cancelled    = status == CANCEL ? 1 : 0
scheduled    = status == OPENCI ? 0 : 1                          // pembagi cancel rate
flown_passenger          = status ∈ {CANCEL, OPENCI} ? 0 : total_passenger
total_seat_configuration = status == CANCEL ? 0 : seats
flight_hour              = status == CANCEL ? 0 : flight_hour
// khusus Revenue
cargo_revenue = status == CANCEL ? 0 : cargo_revenue
total_cost    = status == CANCEL ? 0 : cost_per_hour × flight_hour
```
Untuk flight **CANCEL**, `total_passenger` dan `total_revenue` **tidak di-nol-kan**, karena tiketnya sudah terjual. Akibatnya revenue flight cancel ikut dihitung dengan biaya 0.

### 2.4 Match operating (setelah group)
Field berikut baru diketahui setelah group, jadi difilter di tahap ini:
- **Region**: default `region != "REG Charter"`. Kalau `type=charter` (khusus Manifest), yang diambil justru `region == "REG Charter"`.
- `region` ∈ filter region.
- `route_operating` ∈ filter rute.
- Filter baris milik role (lihat §4).
- Status: `flown` → `flown == 1`, `cancel` → `CANCEL`, `openci` → `OPENCI`.
- Pencarian `q` (lihat §3).

### 2.5 Rasio per flight
Rasio bernilai **null** kalau pembaginya 0, supaya tidak ada pembagian dengan nol dan tidak ada angka 0% yang menyesatkan.
```
seat_empty   = flown ? seats − flown_passenger : 0    // negatif = penumpang melebihi kursi
load_factor  = flown_passenger / seats
// khusus Revenue
profit                 = total_revenue − total_cost
profitable             = flown && profit > 0 ? 1 : 0
break_even_load_factor = flown ? (flown_passenger × cost) / (revenue × seats) : null
cost_perpassenger      = flown ? cost / total_passenger : null
revenue_perhour        = revenue / flight_hour
revenue_perpassenger   = revenue / total_passenger
cost_coverage          = revenue / cost                // "Ticket / cost"
profit_loss            = OPENCI ? null : profit
profit_loss_perhour    = OPENCI ? null : profit / flight_hour
```
**Break-even LF** = LF ÷ (revenue ÷ biaya). Artinya: dengan revenue per penumpang yang sama, LF berapa yang dibutuhkan supaya revenue tiket pas menutup biaya. Kalau nilainya **di atas 100%**, harga tiket terlalu rendah, sehingga pesawat penuh pun tetap rugi.

## 3. Pencarian (`q`)
Teks diubah ke huruf besar, maksimal 40 karakter.
- Kalau cocok dengan pola `^([A-Z]{2})?[- ]?(\d{1,4})$` (`JT-706`, `JT 706`, `706`), yang dicari adalah **nomor flight operating atau marketing** (`flight_numbers` berisi nomornya). Kalau ada kode airline, airline-nya juga harus cocok.
- Kalau tidak cocok, teks dicari sebagai potongan `route_operating` (substring, karakter khusus regex di-escape). Contoh: `SUB-UPG`, `UPG`.

## 4. Filter dan akses

### 4.1 Query string
| Param | Aturan |
|---|---|
| `from`, `to` | `yyyy-mm-dd`, wajib. `to >= from`, maksimal 366 hari |
| `airline`, `departure`, `region`, `route` | Dipisah koma, maksimal 60 nilai per param |
| `type=charter` | Hanya diizinkan di Manifest |
| `status` | `''`, `flown`, `cancel`, atau `openci` |
| `q` | Maksimal 40 karakter |

Kalau ada yang tidak valid, response-nya 400 dengan pesan berbahasa Inggris.

### 4.2 Filter baris milik role
`role.filters` berisi daftar `{field, operator, value[]}`. Yang didukung hanya operator `in` pada `region`, `airline_operating`, `departure`, `route_operating`. Semua filter dipasang dengan AND.
**Kalau ada filter role yang tidak bisa dipasang, request ditolak dengan 403.** Filter tidak boleh diabaikan diam-diam, karena itu berarti menampilkan baris yang tidak boleh dilihat role tersebut.

### 4.3 Permit
`PMT:FLIGHT:<SUB>:<MODULE>:<ACTION>`, dengan SUB = `REVENUE` atau `MANIFEST`:

| Permit | Endpoint | Fungsi |
|---|---|---|
| `…_INSIGHT_VIEW` | `GET /flight/<sub>-insight-view` | Bagian Insight |
| `…_AGGREGATES_VIEW` | `GET /flight/<sub>-aggregates-view` | Tabel Aggregates |
| `…_AGGREGATES_DOWNLOAD` | `GET /flight/<sub>-aggregates-download` | CSV |
| `…_DETAIL_VIEW` | (belum ada) | Bagian Detail, saat ini placeholder "Passenger data not available yet" |
| salah satu `INSIGHT_VIEW` / `AGGREGATES_VIEW` | `GET /flight/filter-options` | Pilihan filter |

### 4.4 Perbedaan sub page
| | Revenue | Manifest |
|---|---|---|
| Membaca field uang | Ya | **Tidak pernah**. Field uang tidak ikut di-query, dan kolom uang dibuang dari format meskipun ada di DB |
| Charter | Tidak (selalu di-exclude) | Bisa, dengan tombol Charter |
| Facet tambahan di insight | – | departures, loads, over capacity |

## 5. Filter options
`GET /flight/filter-options` → `{min, max, airlines[], departures[], regions[]}`
- Hanya mencakup baris yang boleh dilihat role.
- `min` dan `max` adalah tanggal (`YYMMDD`) pertama dan terakhir yang ada datanya. Halaman dibuka di tanggal `max`.
- `regions` tidak menampilkan `REG Charter` dan nilai kosong. Semua daftar diurutkan.

## 6. Insight endpoint

`GET /flight/<sub>-insight-view?from&to&airline&region&departure&type`
- Backend memaksa `from = to`, karena insight selalu satu hari. Parameter `q`, `status` dan `route` diabaikan, karena itu urusan tabel.
- **OPENCI selalu dibuang** (`flight_status != OPENCI`) sebelum facet.
- Tiga query dijalankan paralel.

### 6.1 Grup metrik (`metrics`)
Setiap facet menghasilkan objek berikut, yang merupakan jumlah dari flight operating:
```
key, flights = Σflown, cancelled = Σcancelled, passengers = Σtotal_passenger,
flown_passengers = Σflown_passenger, seats = Σseats, hours = Σflight_hour,
// Revenue saja:
nta, yq, yr, revenue, cost = Σtotal_cost, cargo, ancillary, q
```
Catatan: `passengers` ikut menghitung penumpang flight CANCEL, sedangkan `flown_passengers` tidak.

### 6.2 Isi response
| Field | Periode | Isi |
|---|---|---|
| `summary` | tanggal dipilih | Total |
| `airlines`, `regions`, `routes`, `aircraft` | tanggal dipilih | Per nilai, diurutkan menurut key. Key `""` = data kosong |
| `departures` | tanggal dipilih | Manifest: per bandara asal |
| `loads` | tanggal dipilih | Manifest: jumlah flight flown per kelompok LF: `0-40`, `40-60`, `60-75`, `75-90`, `90-100`, `100+` (batas bawah inklusif, `100+` = LF > 1) |
| `over`, `over_total` | tanggal dipilih | Manifest: 5 flight dengan LF > 100% tertinggi dan jumlah semuanya |
| `history` + `history_from` | `min(tgl 1 bulan lalu, to − 59 hari)` … `to` | Metrik per hari, untuk perbandingan hari, minggu, 30 hari dan bulan |
| `hours`, `slots` + `prime_from` | `to − 29` … `to` (30 hari) | Per jam (`"0"`–`"23"`) dan per `"Mon|Morning"` |
| `baseline` + `baseline_days` | `to − 30` … `to − 1` | **Jumlah** hari-hari sebelumnya. Frontend membaginya dengan `baseline_days` supaya jadi rata-rata per hari |

Semua tanggal awal dipotong ke tanggal data pertama (`history_from`, `prime_from`, baseline), supaya rata-rata tidak dibagi dengan hari yang belum punya data. Kalau belum ada hari sebelumnya, `baseline` kosong dan kartu tidak menampilkan perubahan.

## 7. Aggregates endpoint

`GET /flight/<sub>-aggregates-view?from&to&…&group&page&limit&sort&dir&route&q&status`

### 7.1 Kolom berasal dari format milik role
Format diambil dari `user_format` dengan `menu=FLIGHT`, `sub=<SUB>`, `module=AGGREGATES`, `status=active`, dan `key ∈ role.formats` (role SUPER mendapat semua format). Field dari semua format digabung sesuai urutan, tanpa duplikat. Field yang tidak dikenal dibuang, dan di Manifest field uang juga dibuang. Kalau tidak ada kolom tersisa, response-nya 403 "no Aggregates format is set for this role…".

Katalog kolom (`key` → judul UI, tipe):

| key | Title | type | uang |
|---|---|---|---|
| date_operating | Date | date | |
| month_operating | Month | text | |
| day_operating | Day | text | |
| time_operating | Time | time | |
| time_bucket_operating | Time slot | text | |
| airline_operating | Airline | text | |
| flight_number_operating | Operating no. | text | |
| flight_number_marketing | Marketing count | number | |
| departure | Origin | text | |
| route_operating | Route | text | |
| region | Region | text | |
| flight_status | Status | status | |
| remark | Remark | text | |
| aircraft_type | Aircraft | text | |
| seat_configuration | Configuration | text | |
| total_seat_configuration | Seats | number | |
| total_passenger | Passengers | number | |
| seat_empty | Empty seats | number | |
| load_factor | Load factor | percent | |
| break_even_load_factor | Break-even LF | percent | ✓ |
| flight_hour | Flight hours | decimal | |
| total_revenue | Ticket revenue | money | ✓ |
| total_fare_nta / total_taxes_yq / total_taxes_yr | NTA / YQ / YR | money | ✓ |
| revenue_perhour | Revenue / hour | money | ✓ |
| cost_per_hour | Cost / hour | money | ✓ |
| total_cost | Cost | money | ✓ |
| cost_coverage | Ticket / cost | percent | ✓ |
| revenue_perpassenger | Revenue / passenger | money | ✓ |
| cost_perpassenger | Cost / passenger | money | ✓ |
| profit_loss | Profit / loss | money | ✓ |
| profit_loss_perhour | Profit / loss per hour | money | ✓ |
| cargo_revenue | Cargo | money | ✓ |
| total_fare_ancillary | Ancillary | money | ✓ |
| total_fare_q | Q | money | ✓ |

Field identitas selalu dikirim karena dipakai sebagai judul kartu dan panel: `date_operating, time_operating, airline_operating, flight_number_operating, departure, route_operating, flight_status`.

### 7.2 `group=flight` (default)
- Satu baris per flight operating, **termasuk OPENCI**.
- Setiap baris di halaman itu dilengkapi `marketing[]` = `{number, status, passengers?, revenue?}`, berisi daftar nomor marketing di baliknya, diurutkan menurut nomor. `passengers` dan `revenue` hanya dikirim kalau kolomnya ada di format.

### 7.3 `group=route|airline|region|aircraft|bucket|date`
Field grouping: `route_operating`, `airline_operating`, `region`, `aircraft_type`, `time_bucket_operating`, `date_operating`.
- OPENCI dibuang.
- Kolom yang tampil, berurutan:
  1. kolom grup itu sendiri;
  2. counter **Flights flown** (`flights` = Σflown) dan **Cancelled** (`cancelled`);
  3. kolom format yang **bisa dijumlahkan** (`total_passenger, total_seat_configuration, seat_empty, flight_hour, total_revenue, total_fare_nta, total_taxes_yq, total_taxes_yr, total_cost, profit_loss, cargo_revenue, total_fare_ancillary, total_fare_q`);
  4. kolom format yang berupa **rasio**, dihitung ulang dari jumlah:

| Rasio | Pembilang ÷ penyebut |
|---|---|
| load_factor | Σflown_passenger ÷ Σseats |
| revenue_perhour | Σrevenue ÷ Σhours |
| cost_per_hour | Σcost ÷ Σhours |
| profit_loss_perhour | Σprofit ÷ Σhours |
| cost_coverage | Σrevenue ÷ Σcost |
| revenue_perpassenger | Σrevenue ÷ Σtotal_passenger |
| cost_perpassenger | Σcost ÷ Σtotal_passenger |
| break_even_load_factor | (Σflown_pax × Σcost) ÷ (Σrevenue × Σseats) |
| cancel_rate | Σcancelled ÷ Σscheduled |
| profit_share | Σprofitable ÷ Σflights |
| profit_loss_perflight | Σprofit ÷ Σflights |
| passenger_perflight | Σflown_passenger ÷ Σflights |

- **Kolom pendamping (companion)** otomatis ditambahkan tepat setelah kolom yang dijelaskannya: `cancelled` → **Cancelled (%)**; `total_passenger` → **Passengers / flight**; `profit_loss` → **Profitable flights** (%) dan **Profit / loss per flight**.
- Kolom teks milik satu flight (misalnya Aircraft di grup Route) dibuang, karena tidak bisa dijumlahkan.
- Urutan kolom terdepan: `flights, profit_share, load_factor, break_even_load_factor, revenue_perhour, cost_per_hour, profit_loss, profit_loss_perflight`, lalu kolom sisanya sesuai urutan format.

### 7.4 Total (`data.total`)
Jumlah dari **semua halaman** dengan filter yang sama, tanpa OPENCI. Isinya counter, kolom yang terlihat, dan companion-nya, dengan rasio yang dihitung ulang.

### 7.5 Urutan
- Default untuk flight dan grup Date: tanggal terbaru dulu.
- Default untuk grup lain: `total_revenue` kalau kolomnya ada, kalau tidak `total_passenger`, kalau tidak `flights`. Selalu menurun.
- Sort hanya boleh memakai kolom yang terlihat. Kalau tidak, response-nya 400 "invalid sort".
- Tie-breaker untuk flight: `time_operating` dengan arah yang sama, lalu `_id`. Untuk grup: field grup secara naik.
- `page` minimal 1, `limit` default 20.

### 7.6 Download CSV
`GET /flight/<sub>-aggregates-download` memakai filter, grup, dan sort yang sama, tetapi semua halaman sekaligus.
- UTF-8 dengan BOM. Pemisah kolom `;` dan desimal koma, sesuai regional setting Excel Indonesia.
- Baris header berisi `key` kolom.
- Teks yang diawali `= + - @ tab CR` diberi awalan `'`, untuk mencegah formula injection.
- Nama file: `flight_<sub>_<group>_<YYMMDD from>-<YYMMDD to>.csv`.

## 8. Rentang tanggal tabel (span)
Tabel memakai tanggal yang sama dengan insight, ditambah pilihan span:
- **Day**: tanggal itu saja.
- **Week**: dari hari Senin minggu itu sampai tanggal itu.
- **Month**: dari tanggal 1 sampai tanggal itu.

## 9. Batas & performa
- Timeout query 60 detik. Facet insight dan list+total dijalankan paralel.
- Rentang filter maksimal 366 hari, maksimal 60 nilai per filter.
- Field uang tidak di-query sama sekali di Manifest. Ini lebih aman dan lebih ringan.
