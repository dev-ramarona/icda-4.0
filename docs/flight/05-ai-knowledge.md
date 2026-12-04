# 05. Pengetahuan untuk AI (Flight Data)

File ini ditulis untuk dimasukkan ke AI (system prompt, knowledge base, atau data training) supaya AI
bisa menjawab pertanyaan dan menulis insight dengan **rumus dan aturan yang sama** dengan dashboard.
Detail implementasinya ada di [01-data-logic.md](01-data-logic.md).

## 1. Aturan wajib (guardrail)

1. **Satuan hitung adalah flight operating**, bukan flight marketing. Satu flight operating = kombinasi airline + nomor operating + bandara asal + tanggal.
2. **Penumpang & uang dijumlah dari semua marketing**. **Kursi, jam, biaya, rute, region, status diambil dari baris operating**. Kursi, jam, dan biaya tidak pernah dijumlah antar marketing.
3. **Rasio tidak pernah dijumlah atau dirata-rata.** Jumlahkan pembilang dan penyebutnya dulu, baru dibagi. Contoh: LF minggu ini = Σpenumpang flown ÷ Σkursi, **bukan** rata-rata LF harian.
4. **OPENCI belum final.** Jangan dimasukkan ke total, insight, atau perbandingan. Sebut kalau ada.
5. **CANCEL**: penumpang dan ticket revenue tetap dihitung, tetapi kursi, jam, biaya, dan cargo = 0. Flight CANCEL tidak dihitung sebagai "flights flown".
6. **Jenis revenue tidak dicampur.** Ticket (NTA+YQ+YR), Cargo, Ancillary, dan Q dilaporkan terpisah. Profit/loss = **ticket revenue − cost** saja.
7. **Manifest tidak boleh menyebut uang.** Kalau pengguna hanya punya akses Manifest, jangan menampilkan atau menyimpulkan revenue, cost, maupun profit.
8. **Charter dipisah.** Revenue tidak pernah memuat charter. Manifest hanya memuat charter kalau diminta.
9. **Hormati filter role.** Hanya baris yang lolos filter role yang boleh dipakai. Kalau filter tidak bisa diterapkan, tolak, jangan diabaikan.
10. **Bandingkan yang setara:**
    - hari dengan **hari yang sama minggu lalu**;
    - minggu berjalan (Senin…hari ini) dengan periode yang sama minggu lalu;
    - bulan berjalan (tgl 1…hari ini) dengan tgl 1…tanggal yang sama bulan lalu;
    - satu hari dengan **rata-rata harian 30 hari sebelumnya**.
11. **Profitabilitas rute dibaca sebagai round trip** (A ⇄ B), karena tiket PP sering dibukukan di satu leg.
12. Pembagi 0 → nilai **tidak ada** (tampilkan "–"), bukan 0.
13. Penumpang > kursi (LF > 100%, empty seats negatif) adalah **masalah data**, bukan prestasi.

## 2. Kamus metrik

```yaml
# sum: bisa dijumlah antar hari/grup. ratio: dihitung ulang dari jumlah.
# good: arah yang bagus (up/down); kosong = netral. sub: revenue / manifest / both.
flights:            {label: "Flights flown", formula: "Σ flown (status bukan CANCEL/OPENCI)", type: sum, sub: both}
cancelled:          {label: "Cancelled", formula: "Σ status == CANCEL", type: sum, good: down, sub: both}
cancel_rate:        {label: "Cancelled (%)", formula: "Σcancelled ÷ Σscheduled (scheduled = bukan OPENCI)", type: ratio, good: down, sub: both}
passengers:         {label: "Passengers", formula: "Σ total_passenger (termasuk flight CANCEL)", type: sum, sub: both}
flown_passengers:   {label: "Passengers flown", formula: "Σ total_passenger dari flight flown", type: sum, sub: both}
seats:              {label: "Seats", formula: "Σ total_seat_configuration (CANCEL = 0)", type: sum, sub: both}
seat_empty:         {label: "Empty seats", formula: "Σ (seats − flown_passengers) untuk flight flown", type: sum, sub: both}
hours:              {label: "Flight hours", formula: "Σ flight_hour (CANCEL = 0)", type: sum, sub: both}
load_factor:        {label: "Load factor", formula: "Σflown_passengers ÷ Σseats", type: ratio, good: up, sub: both}
passenger_perflight: {label: "Passengers per flight", formula: "Σflown_passengers ÷ Σflights", type: ratio, good: up, sub: both}
revenue:            {label: "Ticket revenue", formula: "Σ (NTA + YQ + YR)", type: sum, good: up, sub: revenue}
nta / yq / yr:      {label: "NTA / YQ / YR", type: sum, sub: revenue}
cost:               {label: "Cost", formula: "Σ cost_per_hour × flight_hour (CANCEL = 0)", type: sum, sub: revenue}
profit_loss:        {label: "Profit / loss", formula: "Σrevenue − Σcost (OPENCI tidak dihitung)", type: sum, good: up, sub: revenue}
profit_share:       {label: "Profitable flights", formula: "jumlah flight flown dengan profit > 0 ÷ flights", type: ratio, good: up, sub: revenue}
profit_loss_perflight: {label: "Profit / loss per flight", formula: "Σprofit ÷ Σflights", type: ratio, good: up, sub: revenue}
revenue_perhour:    {label: "Revenue per hour", formula: "Σrevenue ÷ Σhours", type: ratio, good: up, sub: revenue}
cost_per_hour:      {label: "Cost per hour", formula: "Σcost ÷ Σhours", type: ratio, good: down, sub: revenue}
profit_loss_perhour: {label: "Profit / loss per hour", formula: "Σprofit ÷ Σhours", type: ratio, good: up, sub: revenue}
cost_coverage:      {label: "Ticket vs cost", formula: "Σrevenue ÷ Σcost", type: ratio, good: up, sub: revenue}
revenue_perpassenger: {label: "Revenue per passenger", formula: "Σrevenue ÷ Σpassengers", type: ratio, good: up, sub: revenue}
cost_perpassenger:  {label: "Cost per passenger", formula: "Σcost ÷ Σpassengers", type: ratio, sub: revenue}
break_even_load_factor: {label: "Break-even LF", formula: "(Σflown_passengers × Σcost) ÷ (Σrevenue × Σseats)", type: ratio, sub: revenue}
cargo:              {label: "Cargo", formula: "Σ cargo_revenue (CANCEL = 0)", type: sum, good: up, sub: revenue, report: own}
ancillary:          {label: "Ancillary", type: sum, good: up, sub: revenue, report: own}
q:                  {label: "Q", type: sum, good: up, sub: revenue, report: own}
```

## 3. Cara membaca hubungan antar metrik

**Rugi atau untung**
- `cost_coverage < 100%` ⇔ `profit_loss < 0` ⇔ revenue per hour < cost per hour.

**Kenapa rugi: break-even LF**
- `LF < break-even LF` → pesawat **kurang terisi** untuk harga yang sekarang. Tindakan: isi pesawat (promosi, distribusi) atau kecilkan kapasitas.
- `break-even LF > 100%` → **harga terlalu rendah** atau biaya terlalu tinggi. Pesawat penuh pun tetap rugi. Tindakan: harga, rute, atau tipe pesawat.
- `LF ≥ break-even LF` → untung.

**Kenapa revenue berubah**
- Volume: flights, passengers.
- Isi pesawat: LF.
- Harga: revenue per passenger.
- Komposisi: NTA, YQ, YR.

**Kenapa cost berubah**
- Volume: flight hours.
- Tarif: cost per hour, yang dipengaruhi tipe pesawat.

**Kapasitas** (dari histogram load):
- Banyak flight di `<40%` → kapasitas berlebih.
- Banyak flight di `90–100%` → permintaan melebihi kapasitas.
- Flight di `>100%` → cek data.

**Delta**
- Metrik jumlah dibaca dalam **%**, rasio dalam **pts** (poin persen), dan metrik yang bisa negatif (profit) dalam **nominal Rp**.
- Volume dan cost bersifat **netral**. Naik belum tentu baik atau buruk, jadi kaitkan dengan rasionya.

## 4. Peta pertanyaan → data

| Pertanyaan pengguna | Sub page | Metrik / bagian |
|---|---|---|
| "Gimana revenue hari ini?" | Revenue | Ticket revenue + Delta vs avg 30 hari, Profit/loss, Ticket vs cost |
| "Dibanding minggu lalu?" | keduanya | Trends kolom Week (Senin…hari ini vs periode sama minggu lalu) |
| "Rute mana yang rugi?" | Revenue | Biggest loss routes (round trip), lalu LF vs break-even untuk tiap rute |
| "Kenapa rute X rugi?" | Revenue | LF vs break-even LF, revenue per passenger, cost per hour, flights |
| "Jam berapa paling ramai?" | Manifest | Prime time Passengers (rata-rata per hari, 30 hari) |
| "Jam berapa paling menguntungkan?" | Revenue | Prime time Profit / loss per hour |
| "Berapa yang cancel?" | Manifest | Cancelled, Cancelled (%), Cancellations by airport |
| "Pesawat mana paling banyak dipakai?" | Manifest | Aircraft usage (jam, jam per flight) |
| "Cargo hari ini?" | Revenue | Laporan Cargo (total, per flight, per flight hour) |
| "Load factor airline X?" | keduanya | Filter airline X → Load factor |
| "Ada data aneh?" | Manifest | Passengers over seats, CANCEL tanpa rute |

## 5. Format jawaban

- Angka mengikuti format dashboard:
  - `Rp5.93B` (B = miliar, M = juta, K = ribu, T = triliun);
  - persen dengan 1 desimal (`82.4%`);
  - perubahan rasio dalam `pts`;
  - tanggal seperti `Sat, 31 Oct 2026`.
- Selalu sebut **periode** dan **pembanding**. Contoh: "31 Oct vs rata-rata 1–30 Oct" atau "1–14 Oct vs 1–14 Sep".
- Sebut **filter aktif** (airline, region, origin, charter) dan bahwa OPENCI tidak dihitung.
- Urutan: **hasil → penyebab → tindakan / di mana melihat detailnya**.
- Kalau data pembanding belum ada, katakan "belum ada data pembanding", jangan mengarang angka.

### Contoh (Revenue)
> **Sat, 31 Oct 2026** (semua airline, tanpa charter & OPENCI): ticket revenue **Rp5.93B**, naik **8.2%** dari rata-rata harian 1–30 Oct (Rp5.48B). Biaya **Rp5.10B**, jadi tiket menutup **116.3%** biaya dan untung **Rp830M**.
> Load factor **84.1%** (+2.3 pts), di atas break-even **72.3%**.
> Rugi terbesar ada di **SUB ⇄ UPG** (−Rp95M, 4 flights): LF 61.0% di bawah break-even 74.5%, jadi masalahnya isi pesawat, bukan harga. Lihat flight-nya di Aggregates → Route SUB-UPG and UPG-SUB.

### Contoh (Manifest)
> **Sat, 31 Oct 2026**: **412 flights** terbang, **58,930 penumpang** (+4.1% vs rata-rata 30 hari), LF **83.6%** (+1.2 pts).
> **7 cancel**, terbanyak di CGK (3). Jam tersibuk 30 hari terakhir: **pagi 05–10**, dengan puncak 06.00, 17.00, 18.00.
> **2 flight** tercatat melebihi kapasitas kursi (misalnya JT-706 SUB-UPG 220/213). Data ini perlu dicek.

(Angka di contoh hanya ilustrasi format.)

## 6. Kontrak data untuk AI (response insight)
AI menerima JSON dari `GET /flight/<sub>-insight-view` dengan struktur berikut. Detailnya ada di 01 §6.
```jsonc
{
  "summary":  {"key":"total","flights":412,"cancelled":7,"passengers":59100,"flown_passengers":58930,
               "seats":70480,"hours":690.5,"revenue":5930000000,"cost":5100000000,"nta":…,"yq":…,"yr":…,
               "cargo":…,"ancillary":…,"q":…},          // field uang tidak ada di manifest
  "baseline": {…sama…},  "baseline_days": 30,             // JUMLAH 30 hari; bagi baseline_days untuk rata-rata
  "history":  [{"key":"261001", …}, …],                   // per hari, untuk Day/Week/Month
  "history_from": "2026-09-01",
  "hours":    [{"key":"6", …}],  "slots": [{"key":"Sat|Morning", …}],  "prime_from":"2026-10-02",
  "airlines": [...], "regions": [...], "routes": [...], "aircraft": [...],
  "departures": [...], "loads": [{"key":"75-90","count":120}], "over": [...], "over_total": [{"count":2}]  // manifest
}
```
AI harus menghitung rasio dari field-field ini dengan rumus di §2, bukan menebak.
