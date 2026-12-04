# 06. Cargo

**Pengguna:** manajemen dan tim kargo. **Pertanyaan yang dijawab:** berapa uang kargo dan berat
kargo hari ini, berapa yield per kg, rute/region/airline mana yang paling banyak kargonya, dan
bagaimana trennya.

Halaman: `/private/flight/cargo`. Sumber data: `cargo_crgsmr` (1 dokumen per penerbangan per
segmen rute, lihat `WEB3_DATA_HANDOVER.md` §6).

## 1. Aturan

- **Uang kargo tidak pernah digabung dengan uang tiket.** Tidak ada "profit incl. cargo" dan tidak
  ada "cargo share" (kargo ÷ (tiket + kargo)). Kargo juga tidak punya cost sendiri.
- **Berat sama penting dengan revenue.** Chargeable weight (kg) tampil di kartu, Trends, daftar
  berperingkat, dan tabel.
- Charter (`REG Charter`) tidak ikut, sama seperti Revenue.
- Filter role dan filter halaman (tanggal, airline, region, origin) sama dengan Ticket revenue.
- Flights, passengers, seats, hours, dan LF diambil dari data flight dengan filter yang sama,
  **hanya sebagai pembanding**.
- Insight selalu satu hari, dengan pembanding rata-rata harian 30 hari sebelumnya (sama dengan
  Revenue). Tidak ada Prime time.
- Ancillary dan Q belum punya halaman: datanya masih diverifikasi.

## 2. Akses & navigasi

| Permit | Untuk |
|---|---|
| `PMT:FLIGHT:CARGO:INSIGHT:VIEW` | Insight + `cargo-options` |
| `PMT:FLIGHT:CARGO:AGGREGATES:VIEW` | Aggregates + `cargo-options` |
| `PMT:FLIGHT:CARGO:AGGREGATES:DOWNLOAD` | Download CSV Aggregates |

Role (sejak 2026-12-04): semua role dengan modul `REVENUE` otomatis mendapat Cargo view, dan
Cargo download kalau aksesnya `DOWNLOAD`. Role modul `CARGO` (`RLE:CARGO:ALL:VIEW:NONE`,
`RLE:CARGO:ALL:DOWNLOAD:NONE`) hanya bisa membuka Cargo, tanpa revenue tiket. Role manifest dan
master tidak mendapat Cargo.

- User yang punya akses Ticket revenue **dan** Cargo melihat tombol pindah halaman
  `Ticket revenue | Cargo` di atas. Tombol ini membawa tanggal dan filter (`d`, `al`, `rg`, `og`).
- Dari Insight tiket, baris kartu kargo punya link **"Open cargo page →"** (hanya kalau punya akses).
- Kargo tetap tampil di Insight tiket sebagai referensi: Cargo revenue dan Chargeable weight.
- Tidak ada metrik uang kargo per flight atau per flight hour (di kartu, Trends, maupun tabel).

## 3. API

| Endpoint | Isi |
|---|---|
| `GET /flight/cargo-options` | `{min, max, airlines, departures, regions}` dari `cargo_crgsmr` |
| `GET /flight/cargo-insight?date&airline&region&departure` | `summary`, `airlines`, `regions`, `routes` (hari dipilih), `history` (per tanggal), `baseline*`. Bentuk metrik = `RevenueMetric` + `cargo`, `weight`, `awb`, `pieces`, `cargo_flights` |
| `GET /flight/cargo-aggregates?from&to&...&group&q&route&sort&dir&page&limit` | Tabel per segmen atau per grup, maks 31 hari |
| `GET /flight/cargo-aggregates/download` | CSV, filter & urutan sama |

`cargo_flights` = jumlah penerbangan berkargo (distinct `primary_key`). `flights` = penerbangan
flown dari data flight. Kunci yang hanya ada di kargo (mis. segmen rute) tetap ikut dengan
`flights` 0.

## 4. Insight

### 4.1 Kartu (3)
| Kartu | Rumus | Angka pendukung |
|---|---|---|
| Cargo revenue | Σ `total_revenue` | Flights with cargo (`n of N flown`), AWB |
| Chargeable weight | Σ `total_chargeable_weight` (kg) | Kg per flight, Pieces |
| Yield per kg | revenue ÷ chargeable weight | Kg per AWB, Revenue per AWB |

### 4.2 Routes / Region & Airline
- Satu pilihan **"Rank lists by: Revenue | Weight"** untuk kedua panel.
- Routes **per arah** (tidak digabung round trip). Klik → Aggregates rute itu.
- Region & Airline bertab. Klik → filter halaman.
- Detail tiap baris: nilai lainnya (kg atau Rp), yield per kg, jumlah flight berkargo, porsi dari total.

### 4.3 Trends and comparison
Komponen yang sama dengan Revenue (`metrics` = `CARGO_METRICS`), pilihan awal **Cargo revenue +
Chargeable weight**.

| Metrik | Satuan |
|---|---|
| Cargo revenue, Cargo yield per kg | uang kargo (`cargo_total`, `cargo_kg`, masing-masing satuan sendiri) |
| Chargeable weight, Kg per flight | `kg`, `kg_flight` |
| Flights, Passengers, Load factor, Passengers per flight | pembanding |

Uang kargo tidak bisa satu chart dengan uang tiket (satuan berbeda di `MONEY_UNITS`). Maks 2 satuan
per chart, jadi misalnya Cargo revenue + Chargeable weight bisa digabung.

## 5. Aggregates

- Range: Day / Week / Month (sama dengan Revenue). Group by: Flight (per segmen), Flight no., Route,
  Airline, Region, Aircraft, Date. Search: nomor flight (`ID-6231`) atau potongan rute.
- Kolom per segmen: Date, Time, Route, Region, Aircraft, Registration, AWB, Pieces, Gross weight,
  Chargeable weight, Cargo revenue, Yield / kg.
- Kolom per grup: Flights with cargo, Chargeable weight, Kg / flight, Cargo revenue, Yield / kg,
  AWB, Pieces, Gross weight.
- Total semua halaman: Flights with cargo, Chargeable weight, Cargo revenue, Yield / kg, Kg / flight.
- Urutan default: tanggal (per segmen / per tanggal), selain itu cargo revenue terbesar.
