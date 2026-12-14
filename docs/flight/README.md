# Flight Data: Revenue & Manifest

Spesifikasi menu **Flight Data** (sub page **Revenue** dan **Manifest**), ditulis dari
implementasi ICDA 7.1 untuk dipakai ulang di ICDA 4.0 dan sebagai bahan training AI.
Semua aturan di sini adalah perilaku yang benar-benar berjalan di 7.1, bukan usulan.

| File | Isi |
|---|---|
| [01-data-logic.md](01-data-logic.md) | Sumber data, cara flight marketing digabung jadi flight operating, semua rumus, filter, API |
| [02-ui-ux.md](02-ui-ux.md) | Kerangka halaman, filter bar, komponen chart, warna, format angka, tabel Aggregates |
| [03-revenue.md](03-revenue.md) | Isi Insight Revenue (untuk manajemen) |
| [04-manifest.md](04-manifest.md) | Isi Insight Manifest (untuk operasional) |
| [05-ai-knowledge.md](05-ai-knowledge.md) | Kamus metrik, aturan membaca insight, guardrail, dan contoh jawaban untuk AI |
| [06-cargo.md](06-cargo.md) | Halaman Cargo: uang & berat kargo, terpisah dari uang tiket |
| [07-manifest-cases.md](07-manifest-cases.md) | Halaman Manifest: insight per kasus sesuai format role (ticket, infant, paper, bagasi & EBT, surcharge, seat assignment, WCHR, IR, crew, Jeddah, booked vs flown, data check) |
| [08-manifest-summary.md](08-manifest-summary.md) | Summary per flight `mnfest_mnfsmr` yang dibaca insight Manifest: field, kapan dibangun, rebuild & backfill |
| [09-manifest-check.md](09-manifest-check.md) | Pemeriksaan kupon Suspect (Surcharge): admin isi kolom sheet, station kirim settlement + bukti (GridFS), status NC / P / C, CSV |
| [10-join-charter.md](10-join-charter.md) | Master Join Flight & Charter: siapa yang boleh mengubah, sinkron flnbjn ke psgdtl/psgsmr, upload CSV |
| [11-error-fix.md](11-error-fix.md) | Upload perbaikan Revenue Error / Manifest Error: kolom yang boleh diubah, CLEAR + jejak, nilai manual menang saat proses ulang |

## Ringkasan dalam 10 baris

1. Data berasal dari satu collection, `flight_aggregate`. Isinya **satu dokumen per flight marketing**.
2. Semua angka dihitung per **flight operating**, yaitu gabungan semua flight marketing dengan airline, nomor operating, bandara asal dan tanggal yang sama.
3. Penumpang dan semua jenis uang **dijumlahkan** dari semua flight marketing. Kursi, jam terbang, biaya, rute, region dan status **diambil dari baris operating**.
4. Status `CANCEL`: penumpang dan revenue tetap dihitung, tetapi kursi, jam, biaya dan cargo dianggap 0.
5. Status `OPENCI` (check-in masih buka) belum final, jadi tidak ikut di insight, total, maupun tabel yang dikelompokkan.
6. Rasio (load factor, revenue per jam, dan sebagainya) **selalu dihitung ulang dari jumlah**, tidak pernah dijumlahkan atau dirata-rata.
7. **Revenue** berisi uang dan laba/rugi, dan tidak menampilkan charter. **Manifest** tanpa uang sama sekali, dan bisa menampilkan charter.
8. Insight selalu menampilkan **satu hari**. Pembandingnya adalah rata-rata harian 30 hari sebelumnya, ditambah perbandingan hari, minggu dan bulan dengan periode sebelumnya.
9. Tabel Aggregates bisa per hari, minggu atau bulan, dan bisa dikelompokkan. Kolom yang tampil ditentukan oleh *format* milik role.
10. Akses diatur oleh permit `PMT:FLIGHT:<REVENUE|MANIFEST|CARGO>:<MODULE>:<ACTION>` dan oleh filter baris milik role.

## Istilah

| Istilah | Arti |
|---|---|
| Flight operating | Penerbangan fisik (pesawat yang benar-benar terbang), misalnya JT-706 SUB tanggal 31 Oct |
| Flight marketing | Nomor penerbangan yang dijual. Satu flight operating bisa punya beberapa nomor marketing (codeshare / nomor lanjutan) |
| Flown | Flight yang statusnya bukan `CANCEL` dan bukan `OPENCI` |
| Load factor (LF) | Penumpang yang terbang ÷ kursi |
| Break-even LF | LF minimum supaya revenue tiket menutup biaya, dengan harga rata-rata per penumpang yang sama |
| Ticket revenue | NTA + YQ + YR (`total_revenue`) |
| Cargo / Ancillary / Q | Jenis revenue lain. Masing-masing punya laporan sendiri dan **tidak** ditambahkan ke ticket revenue |
| Baseline | Rata-rata per hari dari 30 hari sebelum tanggal yang dipilih |
| Round trip (route pair) | Rute A-B dan B-A digabung jadi "A ⇄ B" |
| Prime time | Pola per jam keberangkatan dan per hari dalam seminggu, selama 30 hari terakhir |

Teks UI berbahasa Inggris. Dokumen ini menulis label UI persis seperti yang tampil di layar.
