# 04. Manifest Insight

**Pengguna:** operasional. **Pertanyaan yang dijawab:** berapa flight dan penumpang hari ini, seberapa
penuh pesawatnya, kapan jam sibuknya, di mana pembatalan terjadi, dan data mana yang janggal.

Aturan sub page: **tidak ada uang sama sekali**. Backend tidak meng-query field uang, dan kolom uang dibuang dari format.
Charter bisa dilihat dengan tombol **Charter**, tetapi charter tidak pernah dicampur dengan non-charter. OPENCI tidak ikut di insight.

## 1. Enam StatTile (baris atas)
Semuanya dibandingkan dengan rata-rata harian 30 hari.

| Label | Rumus | Delta | Good | Catatan |
|---|---|---|---|---|
| Flights flown | Σflown | % | netral | |
| Passengers flown | Σflown_passengers | % | netral | |
| Load factor | flown_passengers ÷ seats | pts | up | |
| Passengers per flight | flown_passengers ÷ flights | angka | up | note: `{seats ÷ flights} seats per flight` |
| Flight hours | Σhours | % | netral | |
| Cancelled | Σcancelled | % | **down** | note: `{n} without route data` kalau ada flight CANCEL tanpa rute |

Volume (flight, penumpang, jam) diberi warna netral, karena naik-turunnya mengikuti jadwal dan tidak bisa langsung dinilai baik atau buruk.

## 2. Trends and comparison
Metrik yang tersedia: Passengers, Seats (reference), Load factor, Passengers per flight, Flights, Flight hours, Cancelled (good = down).
**Pilihan awal: Passengers + Seats + Load factor.** Batang penumpang dibaca terhadap garis kursi, dan LF tampil di sumbu kanan.

## 3. Prime time
Metrik: Passengers, Flights, Load factor. Hasilnya menunjukkan jam dan hari tersibuk untuk perencanaan petugas, gate, dan slot.

## 4. Panel

| Panel | Isi | Urutan | Klik |
|---|---|---|---|
| **Flight load** | Histogram jumlah flight flown per kelompok LF: `<40%`, `40–60%`, `60–75%`, `75–90%`, `90–100%`, `>100%`. Tooltip menampilkan persen dari total | Berurutan | – |
| **Busiest departure airports** | `{n} flights`. Detail: `{penumpang} passengers · LF x%` | Flights terbanyak | Filter Origin |
| **Busiest routes** | Penumpang flown. Detail: `{n} flights · LF x%`. Maksimal 30 | Penumpang terbanyak | Aggregates rute itu (per arah) |
| **Airline** | Penumpang flown. Detail: `{n} flights · LF x% · {n} cancelled` | Penumpang terbanyak | Filter airline |
| **Aircraft usage** | `{x} hrs`. Detail: `{n} flights · {jam/flight} hrs per flight · LF x%` | Jam terbang terbanyak | – |
| **Cancellations by airport** | Jumlah CANCEL per bandara asal. Detail: `{n} flights flown`. Hanya bandara dengan cancel > 0 | Cancel terbanyak | Filter Origin |
| **Passengers over seats** | 5 flight dengan LF > 100% tertinggi: `JT-706`, `SUB-UPG · 31 Oct`, `**220** / 213 seats`. Catatan: "Top 5 of {n} flights, data needs checking" | LF tertinggi | – |

Kalau tidak ada flight yang melebihi kapasitas: "No flights over seat capacity."

**Passengers over seats** adalah panel **kualitas data**, bukan prestasi. Penumpang melebihi kursi biasanya berarti
konfigurasi kursi salah, ada bayi/ekstra seat yang ikut terhitung, atau duplikasi manifest. Karena itu `seat_empty` bisa bernilai negatif.

## 5. Charter
- Tombol **Charter** di filter bar → hanya `region == "REG Charter"`. Pilihan Region ikut dikosongkan, karena charter adalah region-nya sendiri.
- Kalimat konteksnya: "Charter only, excluding OPENCI."

## 6. Aggregates di Manifest
- Kolom uang tidak pernah ada.
- Mode compact juga menampilkan Cancelled, Empty seats, dan Seats.
- Sort default tabel grup: **Passengers terbanyak**.
- Contoh alur kerja:
  - Status **Cancelled** + Group by **Route**, untuk melihat rute dengan pembatalan terbanyak.
  - Status **OPENCI**, untuk melihat flight yang check-in-nya masih buka (status ini hanya ada di group Flight).

## 7. Insight yang bisa dibaca dari halaman ini

| Pertanyaan | Dilihat dari |
|---|---|
| Hari ini lebih ramai dari biasanya? | Delta Passengers flown dan Flights flown vs rata-rata 30 hari |
| Pesawat terlalu besar atau kecil untuk rute ini? | LF dan Passengers per flight vs seats per flight. Histogram: banyak flight di `<40%` = kapasitas berlebih, banyak di `90–100%` = kurang kapasitas |
| Jam sibuk untuk penjadwalan petugas? | Prime time: Passengers / Flights |
| Bandara dengan masalah pembatalan? | Cancellations by airport + kolom Day/Week/Month untuk Cancelled di Trends |
| Pemakaian armada? | Aircraft usage (jam per tipe, jam per flight) |
| Data yang perlu dicek? | Passengers over seats, dan "without route data" di tile Cancelled |
