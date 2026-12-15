# ICDA — Handover Data untuk Web Baru (Web ke-3)

Dokumen ini untuk developer/agent yang membangun web baru di atas **database yang sama** dengan
ICDA web sekarang (icda-4.0: backend Go/Gin + frontend Next.js). Isinya: collection mana yang
dibaca, arti setiap field, rumus hitungan yang sudah disepakati, dan model akses
(account → role → permit / format → menu).

Semua aturan di sini diambil dari kode icda-4.0 yang berjalan dan sudah dicek ke data per
**2026-12-02**. Kalau hasil web baru berbeda dengan web sekarang untuk filter yang sama, anggap
web baru yang salah sampai terbukti sebaliknya.

---

## 0. Aturan wajib

1. **Satu database: `icda`** (MongoDB). Tidak ada lagi `icda_7` / `icda_4`. Dulu icda-4.0 membaca
   user dari `icda_7` dan data flight dari `icda_4` (`flight_agregate`, nama field aplikasi).
   Sekarang semuanya dibaca langsung dari `icda`, dan nama field lama diterjemahkan di query
   (lihat §4.1).
2. **Struktur collection lama tidak boleh diubah.** Nama field, tipe (`int32` vs `int64`),
   huruf besar/kecil (`Source`, `Old_yqtxvc`) harus sama persis. Web ICDA lama masih menulis ke
   collection yang sama, dan redesign DB baru direncanakan sekitar akhir 2027.
3. **Data flight hanya dibaca.** Yang boleh ditulis cuma master data `apndix_*` (create/update
   dengan aturan §7) dan collection milik aplikasi (`user_*`, `cargo_crgsmr`).
4. **Proses batch tetap di web lama** (tarik data Sabre/Jeddah, proses PNR, dll). Web baru hanya
   menampilkan data dan mengelola master data.
5. **Tanpa cache.** Kecepatan dicapai lewat index, filter sedini mungkin di field lama,
   `countDocuments`, dan query paralel (lihat §9).
6. **Struktur user web baru berbeda?** Baca §3.8 sebelum menulis apa pun ke `user_*`.

---

## 1. Koneksi & collection

| Item | Nilai |
|---|---|
| Engine | MongoDB 8.x (lokal 8.2), driver Go `go.mongodb.org/mongo-driver/v2` |
| Database | `icda` (env `MONGO_DB_NAME`) |
| URI | env `MONGO_DOMAIN`, contoh `mongodb://localhost:27017` |

### Collection yang dipakai icda-4.0

| Collection | Akses | Isi |
|---|---|---|
| `psglst_psgsmr` | baca | Ringkasan per penerbangan (per record flight number marketing). Sumber semua insight & aggregates. ±310 rb dok. |
| `psglst_psgdtl` | baca | Detail per penumpang per segmen (±170 field). ±600 rb dok. |
| `cargo_crgsmr` | baca (+ import) | Kargo per penerbangan per segmen. Milik aplikasi, nama field sudah nama aplikasi. |
| `apndix_*` (15 tabel) | baca + create/update | Master data (§7). |
| `user_account`, `user_role`, `user_permit`, `user_format`, `user_menu` | baca + tulis | Model akses (§3). Milik aplikasi. |

Collection lama lain (`jeddah_*`, `silvna_*`, `viehst_*`, `psglst_log*`, `allusr_*`, `apndix_keywrd`)
**tidak dipakai** icda-4.0. Skema lengkapnya ada di `docs/DATABASE_HANDOVER.md` (handover dari web lama).

---

## 2. Konvensi data lama

- **Nama field**: 6 huruf singkatan. Akhiran `fl` = flown/aktual (`datefl`, `airlfl`, `flnbfl`,
  `routfl`), `vc` = kupon tiket (`tktnvc`, `routvc`). `prmkey` = primary key bisnis (string gabungan).
- **Tanggal**: `date..` = `int32` **YYMMDD** (mis. `261031`). `mnthfl` = `int32` YYMM.
  `time..` = `int64` **YYMMDDHHmm** (mis. `2610310740`). `ndayfl` = nama hari.
- **Kolom audit aplikasi** (`created`, `updated` di `user_*`, `cargo_crgsmr`) = `int64` **YYYYMMDDHHmm**.
- **Angka campur tipe** (`int32`/`int64`/`double`), baca sebagai number generik.
- **Field kosong biasanya tidak ada** di dokumen (bukan `null`). Selalu pakai default (`$ifNull`).
- **Teks bisa mengandung spasi** (mis. `flnbjn: " "`), jadi trim sebelum membandingkan.

---

## 3. Model akses: account → role → permit / format → menu

Semua collection user memakai field `key` sebagai identitas (kecuali account: `username`).
Index hanya `_id`, jadi keunikan dicek di kode sebelum insert.

**Key selalu 5 segmen** dipisah `:` (sejak 2026-12-04). Segmen = huruf besar/angka; key role dan
nama format boleh memakai `-` untuk gabungan (mis. `REVENUE-MANIFEST`, `FAREBASE-TAXES`):

| Collection | Pola key | Contoh |
|---|---|---|
| `user_permit` | `PMT:<MENU>:<SUB>:<MODULE>:<ACTION>` | `PMT:FLIGHT:REVENUE:INSIGHT:VIEW` |
| `user_format` | `FMT:<MENU>:<SUB>:<MODULE>:<NAMA>` | `FMT:FLIGHT:MANIFEST:DETAIL:INFANT` |
| `user_role` | `RLE:<MODUL>:<REGION>:<AKSES>:<EDIT>` | `RLE:REVENUE:JAWA:VIEW:NONE` |

Urutan field seragam: `key, title, description, <segmen>, <isi>, status, created, updated`.

`status` di semua collection: `active` | `passive` | `inactive`. Data `inactive` diabaikan saat
menghitung hak akses.

### 3.1 `user_account` (71 dok)

| Field | Tipe | Keterangan |
|---|---|---|
| `username` | string | Login, unik (dicek di kode). Case-sensitive. |
| `password` | string | Hash **bcrypt**. Hash baru cost **12**. Hash lama (cost 10, migrasi dari web lama) di-upgrade otomatis saat login berhasil. |
| `email`, `namefull` | string | |
| `role` | string | → `user_role.key` (satu role per user). |
| `status` | string | `active` = normal. `passive` = **wajib ganti password** saat login, lalu otomatis `active`. `inactive` = tidak bisa login. |
| `created`, `updated` | int64 | YYYYMMDDHHmm |

Alur `passive`: akun baru dibuat admin otomatis `passive`, dan password yang direset admin juga
mengembalikan akun ke `passive`. Saat login, akun passive hanya mendapat token ganti password
(claim `mustchange`, tanpa permit/menu) yang cuma boleh memanggil `POST /user/password`
(`{password_old, password_new}`, password baru 8–72 karakter). Berhasil = password baru
disimpan, `status` menjadi `active`, dan token normal dikirim. Frontend mengarahkan semua halaman
ke `/private/password` selama token masih `mustchange`.

### 3.2 `user_role` (46 dok)

| Field | Tipe | Keterangan |
|---|---|---|
| `key` | string | `RLE:<MODUL>:<REGION>:<AKSES>:<EDIT>` (lihat di bawah) |
| `title`, `description` | string | Judul dibentuk dari key, tidak ada yang kembar. |
| `permits` | string[] | Daftar `user_permit.key`. `["SUPER"]` = semua permit. |
| `formats` | string[] | Daftar `user_format.key`. `["SUPER"]` = semua format. |
| `filters` | object[] | Batasan baris data (§3.6). `[]` = tanpa batasan. |
| `status`, `created`, `updated` | | |

Segmen key role:

| Segmen | Nilai |
|---|---|
| MODUL | gabungan dengan urutan tetap: `REVENUE` (revenue tiket + kargo), `CARGO` (kargo saja, tanpa revenue tiket), `MANIFEST`, modul manifest khusus satu format (`TICKET`, `BAGGAGE`, `INFANT`, `WCHR`, `PAPER`, `IR`), `JEDDAH`, `MASTER`, `USER`. Khusus: `SUPER`, `TESTING`. |
| REGION | `ALL` atau kode region (`JAWA`, `SUMATERA1`, `THAILION`, ...) = filter `region` di role |
| AKSES | `VIEW` (lihat saja) atau `DOWNLOAD` (lihat + unduh) |
| EDIT | edit master data: `NONE`, `ALL`, atau daftar sub master (`FAREBASE-TAXES-CURRENCY`) |

Contoh:

```json
{
  "key": "RLE:REVENUE:JAWA:VIEW:NONE",
  "title": "Revenue · Jawa · View",
  "description": "Akses revenue tiket + kargo untuk REG Jawa: melihat data (tanpa unduh).",
  "permits": ["PMT:FLIGHT:REVENUE:INSIGHT:VIEW", "PMT:FLIGHT:REVENUE:AGGREGATES:VIEW", "PMT:FLIGHT:REVENUE:DETAIL:VIEW", "PMT:FLIGHT:CARGO:INSIGHT:VIEW", "PMT:FLIGHT:CARGO:AGGREGATES:VIEW"],
  "formats": ["FMT:FLIGHT:REVENUE:DETAIL:ALL", "FMT:FLIGHT:REVENUE:AGGREGATES:DEFAULT", "FMT:FLIGHT:REVENUE:DETAIL:ERROR"],
  "filters": [{ "field": "region", "operator": "in", "value": ["REG Jawa"] }],
  "status": "active"
}
```

Super admin: `RLE:SUPER:ALL:DOWNLOAD:ALL` dengan `permits`/`formats` = `["SUPER"]`.
Role demo `RLE:TESTING:ALL:DOWNLOAD:NONE`: bisa melihat semua dan menekan download, tapi file
CSV hanya berisi judul kolom + satu baris `USER TESTING: tidak bisa download data asli`.
Data asli tidak pernah di-query. Kalau ada permit view/download baru, role ini perlu di-update manual.

### 3.3 `user_permit` (84 dok)

| Field | Tipe | Keterangan |
|---|---|---|
| `key` | string | `PMT:<MENU>:<SUB>:<MODULE>:<ACTION>`, dibentuk backend dari segmennya. |
| `title`, `description` | string | mis. "View Mileage" |
| `menu` | string | → `user_menu.key` (`MASTER`, `FLIGHT`, `USER`) |
| `sub` | string | → `user_menu.sub[].key` (mis. `REVENUE`, `MILEAGE`) |
| `module` | string | `DATA`, `INSIGHT`, `AGGREGATES`, `DETAIL` |
| `action` | string | `VIEW`, `DOWNLOAD`, `CREATE`, `UPDATE` |
| `method` | string | `GET` / `POST` / `PATCH` (keterangan, tidak masuk key) |
| `endpoint` | string | Path route backend, wajib, mis. `/icda/v1/flight/revenue-insight`. Informasi saja (tidak dipakai untuk otorisasi). |
| `status`, `created`, `updated` | | |

Daftar permit yang ada (semuanya dipakai kode):

| Menu / sub | Permit |
|---|---|
| FLIGHT / REVENUE | `PMT:FLIGHT:REVENUE:INSIGHT:VIEW`, `...:AGGREGATES:VIEW`, `...:AGGREGATES:DOWNLOAD`, `...:DETAIL:VIEW`, `...:DETAIL:DOWNLOAD` |
| FLIGHT / MANIFEST | `PMT:FLIGHT:MANIFEST:DETAIL:VIEW`, `...:DETAIL:DOWNLOAD` |
| FLIGHT / CARGO | `PMT:FLIGHT:CARGO:INSIGHT:VIEW`, `...:AGGREGATES:VIEW`, `...:AGGREGATES:DOWNLOAD` (halaman Cargo, `docs/flight/06-cargo.md`) |
| MASTER / `<SUB>` | `PMT:MASTER:<SUB>:DATA:VIEW`, `...:DATA:DOWNLOAD`, `...:DATA:CREATE`, `...:DATA:UPDATE` untuk SUB = MILEAGE, BLOCKTIME, CHARTER, JOINFLIGHT, FAREBASE, TAXES, REGION, SEATASSIGN, FLIGHTHOUR, FLIGHTNUMBER, CURRENCY, CLASSLEVEL, FREEBAGGAGE, COSTPERHOUR. FLIGHTLIST hanya VIEW + DOWNLOAD. |
| USER / `<SUB>` | `PMT:USER:<SUB>:DATA:VIEW`, `...:DATA:DOWNLOAD`, `...:DATA:CREATE`, `...:DATA:UPDATE` untuk SUB = ACCOUNT, ROLE, FORMAT, PERMIT |

Dihapus 2026-12-04 karena tidak ada route-nya: manifest insight/aggregates, semua upload/update
FLIGHT, dan HOTFILE (fitur ditunda ke tahun depan).

### 3.4 `user_format` (17 dok)

Format = daftar kolom (dan opsional filter baris) untuk tabel detail/aggregates. Backend memilih
format berdasarkan `menu/sub/module`, bukan key.

| Field | Tipe | Keterangan |
|---|---|---|
| `key` | string | `FMT:<MENU>:<SUB>:<MODULE>:<NAMA>`; saat create cukup isi NAMA |
| `title`, `description` | string | |
| `menu` / `sub` / `module` | string | mis. `FLIGHT` / `REVENUE` / `DETAIL` |
| `fields` | string[] | Urutan kolom = nama field **lama** `psglst_psgdtl` (mis. `tktnvc`) atau field turunan (§5.3) |
| `filters` | object[] | Opsional, membatasi baris. Operator `in`, `out`, `regex`. |

Format yang ada:

| key | filter baris |
|---|---|
| `FMT:FLIGHT:REVENUE:AGGREGATES:DEFAULT` | — |
| `FMT:FLIGHT:REVENUE:DETAIL:ALL` | — |
| `FMT:FLIGHT:REVENUE:DETAIL:ERROR` | `slsrpt in [NOT CLEAR]` |
| `FMT:FLIGHT:REVENUE:DETAIL:THAILION` | `provnc in [REG Thai Lion]` |
| `FMT:FLIGHT:MANIFEST:DETAIL:ALL` | — |
| `FMT:FLIGHT:MANIFEST:DETAIL:ERROR` | `mnfest in [NOT CLEAR]` |
| `FMT:FLIGHT:MANIFEST:DETAIL:TICKET` | — |
| `FMT:FLIGHT:MANIFEST:DETAIL:BAGGAGE` | — |
| `FMT:FLIGHT:MANIFEST:DETAIL:SURCHARGE` | — |
| `FMT:FLIGHT:MANIFEST:DETAIL:SEATASSIGN` | — |
| `FMT:FLIGHT:MANIFEST:DETAIL:INFANT` | `isitif in [INF]` |
| `FMT:FLIGHT:MANIFEST:DETAIL:WCHR` | `isitwc in [WCHR]` |
| `FMT:FLIGHT:MANIFEST:DETAIL:PAPER` | `codels regex [TKT]` |
| `FMT:FLIGHT:MANIFEST:DETAIL:IR` | `isitir in [IR]` |
| `FMT:FLIGHT:MANIFEST:DETAIL:CREW` | `isitnr in [STAFF, NONREV]` |
| `FMT:FLIGHT:MANIFEST:DETAIL:JEDDAH` | `routvf regex [JED]` |
| `FMT:FLIGHT:MANIFEST:DETAIL:PALL` | — (33 kolom format PALL, sejak 2026-12-04) |
| `FMT:FLIGHT:MANIFEST:DETAIL:OVERPAX` | — (baris per flight + cabin, bukan per penumpang; `handler_flight_overpax.go`, sejak 2026-12-14) |

Isi `fields` lengkap setiap format: baca langsung dari DB (`db.user_format.find({}, {key:1, fields:1})`).

Role manifest khusus (mis. `RLE:INFANT:ALL:DOWNLOAD:NONE`) hanya memegang satu format. Backend
hanya menawarkan format yang ada di role, dan filter baris format selalu dipasang, jadi user
role itu hanya bisa melihat baris infant.

### 3.5 `user_menu` (3 dok)

| Field | Tipe | Keterangan |
|---|---|---|
| `key` | string | `MASTER`, `FLIGHT`, `USER` |
| `title`, `detail`, `description` | string | |
| `path` | string | `/master`, `/flight`, `/user` |
| `icon` | string | nama ikon lucide (`database`, `plane`, `users`) |
| `sequence` | int32 | urutan tampil |
| `sub` | object[] | `{key, title, description}`. MASTER: 15 tabel master; FLIGHT: `MANIFEST`, `REVENUE`, `CARGO` |
| `status`, `created`, `updated` | | |

### 3.6 Arti `filters` di role

Filter role membatasi **baris** data yang boleh dilihat user di semua menu flight.

```json
{ "field": "region", "operator": "in", "value": ["REG Jawa"] }
```

- `field` hanya boleh `region`, `airline_operating`, `departure`, `route_operating` (nama
  field aplikasi, §4.1). `region` diterjemahkan ke `provnc` di `psglst_psgsmr`/`psglst_psgdtl`,
  dan dipakai apa adanya di `cargo_crgsmr`. Field lain ditolak saat simpan role, dan kalau tetap ada
  di DB, request data flight ditolak 403 (tidak diabaikan diam-diam).
- `operator`: `in` → `$in`, `out` → `$nin`. (Filter **format** juga mengenal `regex`.)
- `field` kosong atau `"All"` (case-insensitive) = tanpa batasan.
- Beberapa filter = AND.
- Di daftar pilihan region, opsi "All Region" hanya muncul kalau role tidak punya filter.
- Thai Lion memakai `REG Thai Lion` (nilai di `psglst_psgsmr`). Catatan data: `apndix_provnc` dan
  sebagian `psglst_psgdtl`/`cargo_crgsmr` memakai ejaan `REG Thail Lion`.
- Pembatasan baris manifest (infant, wchr, ...) dilakukan lewat filter **format**, bukan role.

### 3.7 Cara menghitung hak akses efektif (login & refresh)

1. Cari account (`status` active/passive), cocokkan bcrypt. Kalau username tidak ada, tetap
   jalankan bcrypt dummy supaya waktu respon sama (anti user enumeration). Login dibatasi
   rate limit. Akun `passive` hanya mendapat token ganti password (§3.1).
2. Ambil role. Kalau `status = inactive` → tolak.
3. **Permits efektif** = permit di role yang ada di `user_permit` dan tidak `inactive`.
   `SUPER` dibiarkan apa adanya.
4. **Formats efektif** = format di role yang ada dan tidak `inactive` (`SUPER` apa adanya).
5. **Menu** = menu aktif (urut `sequence`) yang punya minimal satu permit efektif dengan
   `permit.menu = menu.key`. Sub menu = sub yang punya permit dengan `permit.sub = sub.key`.
   SUPER = semua menu & sub.
6. Otorisasi endpoint: lolos kalau user punya `SUPER` atau salah satu permit yang diminta.
   Endpoint dinamis membentuk key dari URL, mis. `/master/update/region` →
   `PMT:MASTER:REGION:DATA:UPDATE`.
7. Format detail yang boleh dipakai = format `menu=FLIGHT, module=DETAIL` yang ada di formats
   efektif **dan** user punya `PMT:FLIGHT:<format.sub>:DETAIL:VIEW`. Download butuh
   `...:DETAIL:DOWNLOAD` untuk sub format tersebut.

Token di icda-4.0: access JWT 15 menit, refresh JWT 7 hari (secret berbeda). Pelajaran dari
produksi: daftar permit/format/menu role besar membuat token >4 KB, sehingga ditolak browser
(batas cookie) dan load balancer (batas header). icda-4.0 mengompres ketiganya ke satu claim
`pack`. Web baru sebaiknya menyimpan sesuatu yang kecil di token (mis. role + versi) dan membaca
hak akses dari server.

### 3.7a `user_log`: activity log (sejak 2026-12-04)

Satu dokumen per aksi user, **disimpan selamanya** (tanpa TTL). Ditulis backend di belakang
(goroutine), jadi tidak memperlambat request. Index: `time`, `username + time`, `action + time`.

| Field | Tipe | Keterangan |
|---|---|---|
| `time` | int64 | **YYYYMMDDHHmmss** (waktu server) |
| `username`, `role` | string | Pelaku. Login gagal: username yang diketik. |
| `action` | string | `LOGIN`, `LOGIN_FAILED`, `PASSWORD`, `VIEW`, `DOWNLOAD`, `CREATE`, `UPDATE` |
| `menu`, `sub`, `module` | string | Sama dengan segmen permit, mis. `FLIGHT` / `REVENUE` / `INSIGHT` |
| `method`, `path` | string | Route backend |
| `params` | object | Query string (filter yang dipakai), nilai >300 karakter dipotong |
| `target` | string | Data yang disentuh: username, key role/format/permit, prmkey master, key format detail |
| `changes` | object[] | CREATE/UPDATE: `{field, old, new}` hanya field yang berubah. Hash password tidak pernah dicatat (hanya `password: (changed)`). |
| `result` | int | HTTP status. Akses yang ditolak (403) ikut tercatat. |
| `ip` | string | IP asli user (diteruskan Next lewat `X-Forwarded-For`) |
| `duration_ms` | int64 | |

Yang dicatat: login (berhasil/gagal), ganti password, membuka data (revenue/cargo insight &
aggregates, detail, tabel master, daftar user, log), download, create/update user & master.
Yang **tidak** dicatat: options, daftar key, menus, summary, info, refresh token.

Akses: `PMT:USER:LOG:DATA:VIEW` (`GET /user/logs`) dan `PMT:USER:LOG:DATA:DOWNLOAD`
(`GET /user/download/log`). Filter: `date_start`/`date_end` (maks 31 hari, default hari ini),
`username`, `action`, `menu`, `search`, `issue=1` (= login gagal). Role dengan modul `USER`
mendapat log view (+download kalau aksesnya DOWNLOAD).

### 3.7b Kartu KPI halaman Users & access (sejak 2026-12-04)

`GET /user/summary` (butuh salah satu permit `PMT:USER:<SUB>:DATA:VIEW`; tiap bagian hanya
dikirim kalau user punya permit view sub itu). Dihitung langsung, tanpa cache:

| Sub | Isi | "Perlu perhatian" (hanya data tidak `inactive`) |
|---|---|---|
| ACCOUNT | total, active/passive/inactive, dibuat 30 hari terakhir | `role` tidak ada atau role-nya `inactive` |
| ROLE | total, status, rata-rata permit per role | tidak dipakai akun mana pun, atau `permits` kosong |
| FORMAT | total, status, menu terbanyak | tidak dipasang di role mana pun |
| PERMIT | total, status, menu terbanyak | tidak dipasang di role mana pun |

`SUPER` di role tidak dihitung sebagai memakai semua format/permit. List `/user/accounts|roles|formats|permits`
menerima `issue=1` untuk menampilkan hanya data "perlu perhatian". Di UI setiap tab adalah halaman
sendiri (`/private/user/accounts|roles|formats|permits`, overview `/private/user` = Your access);
kartu = link ke halaman itu, tombol "n … →" membuka `/private/user/<tab>?issue=1`. Lihat
`docs/FRONTEND_CONVENTIONS.md`.

### 3.8 Kalau struktur role/permit web baru berbeda

icda-4.0 masih membaca `user_*` dengan struktur di atas. Jangan menulis dokumen dengan bentuk
lain ke collection yang sama, karena login web sekarang bisa rusak (mis. role tanpa `permits`
membuat user kehilangan akses).

Pilihan yang aman:

1. **Collection terpisah untuk web baru** (mis. prefix lain), lalu migrasi sekali dari `user_*`
   dengan mapping. Ini paling aman.
2. **Collection yang sama hanya dengan menambah field baru.** Field lama tetap ada dan tetap
   diisi, field tambahan boleh. Jangan rename atau hapus field lama.

Yang harus tetap setara apa pun strukturnya:

| Konsep | Di icda-4.0 | Wajib dipertahankan |
|---|---|---|
| Identitas permit | `key` = `PMT:<MENU>:<SUB>:<MODULE>:<ACTION>` | Key permit sama, supaya role bisa dipetakan 1:1 |
| Role → permit | `role.permits[]` (berisi key) | `SUPER` = semua |
| Role → format | `role.formats[]` | `SUPER` = semua |
| Batasan data | `role.filters[]` field aplikasi + `in`/`out` | Nilai region persis (`REG Jawa`, `REG Sul-Pap 1`, …) |
| Menu dari permit | menu/sub tampil kalau ada permit di menu/sub itu | |
| Status | `inactive` tidak dihitung | |
| Password | bcrypt (cost 10 lama, 12 baru) | Bisa diverifikasi library bcrypt mana pun, jadi user tidak perlu reset |

---

## 4. Ringkasan flight: `psglst_psgsmr`

Satu dokumen = satu **record flight number marketing** per tanggal per leg. Penerbangan yang
digabung (join) punya beberapa record (lihat §4.3).

`prmkey` = `airlfl + flnbfl + depart + datefl`, mis. `JT853PLW260418`.

### 4.1 Mapping nama field aplikasi ↔ field lama

Kode icda-4.0 memakai nama aplikasi di semua filter/sort/response, lalu menerjemahkannya ke field
lama. Filter yang hanya ganti nama dijalankan **sebelum** proyeksi (cepat, bisa pakai index).

| Field aplikasi | Field lama | Catatan |
|---|---|---|
| `primary_key` | `prmkey` | |
| `airline_operating` | `airlfl` | |
| `aircraft_type` | `airtyp` | |
| `departure` | `depart` | |
| `flight_hour` | `flhour` | default 0 |
| `flight_number_marketing` | `flnbfl` | |
| `flight_number_join` | `flnbjn` | sering tidak ada / `""` / spasi |
| `flight_number_operating` | *(hitungan)* | `trim(flnbjn)`; kalau kosong → `flnbfl` (§4.3) |
| `flight_status` | `flstat` | |
| `day_operating` | `ndayfl` | |
| `date_operating` | `datefl` | int32 YYMMDD |
| `month_operating` | `mnthfl` | |
| `time_operating` | `timefl` | int64 YYMMDDHHmm |
| `time_bucket_operating` | *(hitungan)* | dari jam `timefl` (§4.2) |
| `region` | `provnc` | |
| `route_operating` | `routfl` | mis. `CGK-UPG` |
| `seat_configuration` | `seatcn` | teks, mis. `12/144` |
| `total_seat_configuration` | *(hitungan)* | jumlah semua angka di `seatcn`: `12/144` → 156 |
| `total_passenger` | `totpax` | |
| `total_fare_nta` | `totnta` | |
| `total_taxes_yq` | `tottyq` | |
| `total_taxes_yr` | `tottyr` | |
| `total_fare_q` | `totqfr` | |
| `total_fare_ancillary` | `totfae` | |
| `cost_perhour` | `costph` | kalau tidak ada → `apndix_costph.costph` per `airlfl`, kalau tetap tidak ada → 0 |

Field lama `totrev`, `totrph`, `totcph`, `loadfc` **tidak dipakai**. Semua dihitung ulang dengan
rumus di §4.2 supaya konsisten.

### 4.2 Rumus

Filter default: **`flstat = "PDC"`** (sudah terbang) kecuali user memilih status lain. CANCEL/OPENCI
tidak punya revenue dan sebagian besar tanpa rute/region.

| Metrik | Rumus |
|---|---|
| Revenue | `total_revenue = totnta + tottyq + tottyr` |
| Cost | `total_cost = cost_perhour × flight_hour` |
| Load factor | `pax / seat` (seat = `total_seat_configuration`) |
| RPH (revenue per hour) | `revenue / flight_hour` |
| CPH (cost per hour) | `cost / flight_hour` |
| RPP (revenue per pax) | `revenue / pax` |
| Profit | `revenue − cost` (kargo tidak punya cost) |
| Flight profit | penerbangan dengan `RPH ≥ CPH` |
| Profit % | `flight profit / jumlah flight` |
| Profit score | `max(0, revenue − cost) × profit %` |
| Loss score | `max(0, cost − revenue) × loss %` |

Aturan agregasi: **rasio selalu dihitung ulang dari total** (`Σrev / Σflh`), bukan rata-rata rasio.
Pembagian dengan 0 menghasilkan 0.

Time bucket dari jam `timefl` (`(timefl / 100) mod 100`): Dawn 0–4, Morning 5–10,
Afternoon 11–14, Evening 15–18, Night 19–23. Kalau `timefl` tidak ada → `""`.

### 4.3 Flight number join & penggabungan penerbangan fisik

Ketika beberapa flight digabung ke satu pesawat, setiap flight number asal tetap punya record
sendiri di psgsmr. Record-record ini membawa **seat config dan flight hour pesawat yang sama**.

Contoh JT 853, 18 April 2026, PLW-UPG:

| flnbfl | flnbjn | seat | flh | pax |
|---|---|---|---|---|
| 1853 | 853 | 215 | 1.17 | 28 |
| 853 | 853 | 215 | 1.17 | 151 |

Secara fisik: **1 flight, 215 seat, 1.17 jam, 179 pax**. Kalau dijumlah begitu saja hasilnya
2 flight, 430 seat, dan 2.33 jam (salah). Bulan Oktober 2026 selisihnya: 34.267 record vs
30.167 penerbangan fisik, dan flight hour 64.056 vs 56.803.

**Aturan (wajib untuk semua hitungan agregat):**

1. `flight_number_operating` = `trim(flnbjn)`. Kalau kosong (tidak ada, null, `""`, spasi) →
   `flnbfl`. Ini nomor yang dipakai untuk grouping "per flight number".
2. Sebelum dihitung apa pun, record join disatukan menjadi satu penerbangan dengan kunci
   **`datefl + airlfl + flight_number_operating + routfl`**. Record **tanpa** join tidak digabung
   (tetap satu record = satu penerbangan).
3. **Dijumlahkan**: pax, NTA, YQ, YR, Q, ancillary, revenue. Simpan juga daftar `prmkey` semua
   record (untuk mencocokkan kargo) dan daftar `flnbfl` asal.
4. **Diambil sekali dari flight utama** (record yang `trim(flnbfl) = flight_number_operating`):
   seat config, flight hour, cost/hour, tipe pesawat, jam terbang, time bucket, region, status.
   Kalau tidak ada flight utama, pakai record dengan seat terbesar.
5. Setelah itu baru hitung cost, LF, RPH, flight profit, dsb. untuk penerbangan gabungan.

Implementasi icda-4.0 (`flightOperated`) supaya tetap cepat: record tanpa join
(`flnbjn ∈ {null, ""}`) langsung lewat, dan hanya record ber-join yang masuk `$group`, lalu
keduanya digabung dengan `$unionWith`. Tambahan waktunya sekitar 0,2–0,3 detik untuk satu bulan
data. Kalau semua record di-`$group`, query 12 bulan jadi 3× lebih lambat.

Pengecualian: tabel "Per flight" (daftar record mentah) tetap per record, sesuai permintaan user.

Filter flight number pada tampilan per flight number dijalankan **setelah** penggabungan:
penerbangan cocok kalau nomor join **atau** salah satu nomor asal cocok. Kalau difilter sebelum
digabung, pax record lain hilang padahal seat tetap penuh, sehingga LF jadi salah (contoh nyata:
8,4% vs 85,5%).

### 4.4 Tampilan yang ada di icda-4.0 (acuan perilaku)

**Insight (Performance overview)** — filter role + airline + region (+ route opsional), tanggal
laporan D (default tanggal data terakhir):
- Jendela **31 hari**: `D−30 … D`, hanya penerbangan dengan `revenue > 0`.
- KPI card: hari D vs rata-rata harian hari-hari sebelumnya di jendela itu (jumlah dibagi jumlah
  hari, rasio dari total).
- Trend chart: daily (31 hari) / day-to-day (hari yang sama, 12 minggu) / week-to-week (blok 7 hari
  yang berakhir di D, 12 blok) / month-to-month (12 bulan kalender, bulan berjalan = MTD).
- Best/worst (top 10): per **route**. Kalau satu route dipilih → per **airline + flight number
  operating** (label "JT 774"). Ukuran: score (profit/loss score) atau RPH, periode hari D atau
  30 hari. Route yang tidak terbang di periode itu dibuang.
- Time bucket: metrik per slot waktu (urut Dawn → Night).
- Daftar route untuk filter = route yang terbang di 31 hari itu sesuai airline/region.
  Mengganti airline/region mereset route.

**Flight list – Per flight** (record mentah, paginasi, `countDocuments` kalau semua filter
di field lama). Filter: tanggal, airline, departure, flight number (cocok dengan operating atau
marketing, regex), route (regex). Urut `datefl` desc, `prmkey` desc.

**Flight list – Per flight number** (penerbangan fisik digabung per airline + flight number
operating, plus kargo):
- Rentang default 31 hari sampai tanggal data terakhir, maksimal 366 hari.
- Tanpa filter revenue, supaya total sama dengan Per flight.
- Kolom: flight, hari terbang, seat, pax, LF, flh, rev, cost, profit, RPH, CPH, RPP, profit %,
  daftar nomor asal ("join of …"), routes, regions.
- Kolom kargo (flight dengan kargo, AWB, chargeable weight, revenue kargo, yield, total revenue =
  pax + kargo) tampil untuk semua user revenue, dibatasi region role yang sama.
- Urut airline, lalu flight number secara numerik.

---

## 5. Detail penumpang: `psglst_psgdtl`

Satu dokumen = satu penumpang per segmen (±170 field, daftar kelompok ada di
`docs/DATABASE_HANDOVER.md` §3.2). Beberapa field memakai huruf kapital (`Old_yqtxvc`,
`Old_yrtxvc`, `Rmkvcr`, `Rmkend`), jadi tulis persis.

### 5.1 Query

- **Tanggal wajib**, `datefl` rentang maksimal **31 hari** (collection besar).
- Filter role diterjemahkan ke field lama (`region` → `provnc`). Ditambah filter format (§3.4).
- Filter user: airline (`airlfl`), departure (`depart`), flight number (`flnbfl`, nol di depan
  dibuang: `0885` → `885`), route (`routfl` regex), search (regex di `tktnvc`, `tktnfl`, `pnrcde`,
  `nmelst`, `nmefst`).
- Proyeksi hanya field di format (+ field yang dibutuhkan field turunan).
- Urut `datefl` asc, `prmkey` asc.
- Batas tanggal input (min/max) diambil dari `psglst_psgsmr` (lebih ringan) dengan filter role
  dan `flstat=PDC`.

Semua regex dari input user harus di-escape (`regexp.QuoteMeta`) dan case-insensitive.

### 5.2 Index `psglst_psgdtl` yang ada

`prmkey`, `airlfl`, `datefl`, `mnfest`, `slsrpt`, `routfl`, `isitfl`, `flnbfl`, `depart`,
`{datefl, prmkey}`, `{flnbfl, datefl, depart, airlfl}`.

### 5.3 Field turunan (boleh dipakai di `user_format.fields`)

| Field | Rumus |
|---|---|
| `status_sa`, `note_sa` | Status seat assignment (aturan SABDA web lama), dicek berurutan: `isitct=CT` → CLEAR/CHARTER FLIGHT; `airlfl+seatcn+seatpx` ada di `apndix_seatsa` → CLEAR/SEAT FREE; `seatcn` 436/440 → CLEAR/WIDE BODY; nama mengandung `STCR` → CLEAR/STCR; `gpcdae` mengandung `SA` → CLEAR/EMD PRE RESERVED SEAT ASSIGNMENT; `agtdcr` mengandung `OT1` → UNCLEAR/BOOKING BY BOOK CABIN; selain itu UNCLEAR/PRINT HISTORY CHECK-IN |
| `excess_baggage` | `ftotbt − wtotbt` |
| `should_pay` | `ptotbt + ftotbt − wtotbt` |
| `irregularity` | `"<codeir> <airlir><flnbir>/<dateir>"` kalau `codeir` ada |
| `issued_by` | `hmeloc + agtdie` |
| `paper_ticket` | `"TKT"` kalau `codels` mengandung `TKT`. Field lama `isitpt` sebagian tersimpan sebagai ekspresi, jadi jangan dipakai. |

`apndix_seatsa` dibaca ulang setiap request (±500 dokumen) supaya perubahan master langsung berlaku.

---

## 6. Kargo: `cargo_crgsmr`

Collection milik aplikasi (dibuat dari ekspor CSV kargo, di-import user dengan `mongoimport`).
Satu dokumen = satu penerbangan per segmen route. Nama field sudah nama aplikasi, jadi filter role
(`region`) berlaku langsung.

| Field | Tipe | Keterangan |
|---|---|---|
| `cargo_key` | string | `primary_key + "-" + arrival`, mis. `ID6136SUB260630-UPG` |
| `primary_key` | string | **= `psglst_psgsmr.prmkey`** (penghubung ke data penumpang) |
| `date_operating` | int32 | YYMMDD |
| `day_operating`, `month_operating`, `time_operating`, `time_bucket_operating` | | sama dengan §4 |
| `airline_operating`, `flight_number_operating`, `departure`, `arrival`, `route_operating`, `region` | string | |
| `aircraft_type`, `registration` | string | |
| `total_awb` | int | jumlah AWB |
| `total_pieces`, `total_gross_weight`, `total_chargeable_weight` | number | kg |
| `total_revenue` | number | IDR |
| `revenue_perkg` | number | yield |
| `created` | int64 | |

Index (dibuat otomatis saat backend start): `{date_operating:-1, primary_key:-1}`,
`{region:1, date_operating:-1}`, `{cargo_key:1}`.

Aturan:
- **Akses** (sejak 2026-12-04): halaman Cargo sendiri memakai permit `PMT:FLIGHT:CARGO:*`
  (lihat `docs/flight/06-cargo.md`). Di Insight tiket kargo tetap tampil sebagai referensi bagi
  siapa pun yang bisa melihat revenue, dibatasi filter region role yang sama.
- **Uang kargo tidak pernah digabung dengan uang tiket** (sejak 2026-12-04): "cargo share" dan
  "profit incl. cargo" di bawah sudah dihapus.
- **Insight Passenger**: kargo dijumlah langsung dari `cargo_crgsmr` per tanggal / route (atau
  airline + flight number kalau satu route dipilih) / time bucket dengan filter yang sama
  (role, airline, region, route, tanggal), lalu digabung ke baris penumpang. Tidak pakai
  `$lookup` per penerbangan (tanpa index `primary_key` timeout, dengan index +3 dtk/bulan all region).
  Metrik: cargo revenue, cargo share = kargo / (pax + kargo), profit incl. cargo = profit pax +
  revenue kargo. Ranking best/worst tetap dari penumpang. Kargo dari penerbangan dengan revenue
  pax 0 tetap terhitung (±2,8% revenue kargo). Data kargo lokal mulai Juni 2026.
- **Per flight number**: kargo ditempel per penerbangan fisik lewat `primary_key` (lihat bawah).
- Kargo **tidak berdiri sendiri**) di laporan gabungan. Kargo ditempelkan ke penerbangan penumpang
  lewat `primary_key`. Untuk penerbangan join, kargo dari semua `prmkey` record join masuk ke satu
  penerbangan fisik.
- Kargo tidak punya cost: profit tetap dari penumpang, `total revenue = revenue pax + revenue kargo`.
- Yield = `revenue kargo / chargeable weight`.
- Kargo **bukan** bagian dari revenue penumpang (`totnta/tottyq/tottyr`). Jangan dijumlah dua kali.

---

## 7. Master data: `apndix_*`

Aturan menulis (meniru web lama, wajib):
- **Satu record per `prmkey`**, diubah di tempat. Tidak membuat record baru per versi.
- Create: tolak kalau key sudah ada (HTTP 409). `hstory = ""`.
- Update: nilai lama ditambahkan ke `hstory` sebagai `YYMMDD@<isi>`, dipisah `|`, lalu
  `datend` = tanggal perubahan (int32 YYMMDD). Update yang mengubah key juga dicek bentrok.
- `updtby` = `username` pengubah (untuk tabel yang punya field ini).
- Tipe simpan harus sama dengan data lama (kolom "tipe" di bawah).
- Teks key di-uppercase dan divalidasi pola (route `^[A-Z]{3}(-[A-Z]{3})+$`, airline
  `^[A-Z0-9]{2}$`, flight `^[0-9]{1,4}[A-Z]?$`, airport `^[A-Z]{3}$`, jam `^\d{1,2}:[0-5]\d$`).

| Sub (permit) | Collection | Key | `prmkey` | Field edit (tipe) | Riwayat `hstory` |
|---|---|---|---|---|---|
| MILEAGE | `apndix_milege` | `routfl` | — | `milege` int64 | — |
| BLOCKTIME | `apndix_blockt` | `routfl`, `plntyp` | `routfl-plntyp` | `blockt` int32, `Source` str (**S kapital**) | — |
| CHARTER | `apndix_chrter` | `datefl`, `airlfl`, `flnbfl`, `routfl` (key boleh diubah) | `airlfl+flnbfl+routfl+datefl` | — | — |
| JOINFLIGHT | `apndix_fljoin` | `datefl`, `airlfl`, `flnbfl`, `depart` | `airlfl+flnbfl+depart+datefl` | `arrivl` str, `flnbjn` str, `totpax` int32, `statjn` str | — |
| FAREBASE | `apndix_frbase` | `airlfl`, `routfl`, `clssfl`, `frbcde` | `airlfl+routfl+frbcde` | `frbnta`, `frbsbr` int32 | `frbsbr` lama |
| TAXES | `apndix_frtaxs` | `airlfl`, `routfl`, `cbinfl` (C/Y) | `airlfl+routfl+cbinfl` | `ftfuel`, `ftaptx`, `ftiwjr`, `ftaxyr` int32, `ftppnx` double, `ftothr` str | `yq:<ftfuel>/apt:<ftaptx>/p4:<ftiwjr>/yr:<ftaxyr>/id:<ftppnx>` |
| REGION | `apndix_provnc` | `routfl` | — | `provnc` str | — |
| SEATASSIGN | `apndix_seatsa` | `airlfl`, `seatcn`, `seatpx` (key boleh diubah) | — | — | — |
| FLIGHTLIST | `apndix_fllist` | — | — | **read-only** (hasil proses) | — |
| FLIGHTHOUR | `apndix_flhour` | `airlfl`, `flnbfl`, `routfl` | `airlfl+flnbfl+routfl` | `fmhour` str `H:MM`, `airtyp` str, `airmls` int32 | `fmhour` lama |
| FLIGHTNUMBER | `apndix_flnbls` | `airlfl`, `flnbfl` | `airlfl+flnbfl` | `routmx` str | `routmx` lama |
| CURRENCY | `apndix_currcv` | `crcode` | — | `crctry`, `crname` str, `crrate` double | — |
| CLASSLEVEL | `apndix_clsslv` | `rbdcls` | — | `lvlcls` int32, `cbncls` str, `dscont` double | — |
| FREEBAGGAGE | `apndix_hfbalv` | `levelr` int32 | — | `airlfl`, `clssfl`, `routfl`, `source` str, `hfbabt` int32 | — |
| COSTPERHOUR | `apndix_costph` | `airlfl` | — | `costph` int64 | — |

Field turunan saat simpan:
- FAREBASE (create): `scdkey = airlfl + routfl + clssfl` (+ `RT` kalau round trip). Input
  "trip" (OW/RT) hanya ada di form, tidak disimpan.
- TAXES: `depart = 3 huruf pertama routfl`.
- FLIGHTHOUR: dari `fmhour` "1:40" → `floath = 1.6667`, `flhour = round(1.6667, 2)`; `dateup = datend`.
- FLIGHTNUMBER (create): `datefl = hari ini`.
- `datend` diisi hari ini untuk FAREBASE, TAXES, FLIGHTHOUR, CURRENCY.
- `updtby` diisi untuk MILEAGE, CHARTER, FAREBASE, TAXES, REGION, FLIGHTHOUR.

Pengaruh master ke hitungan: `apndix_costph` = fallback cost/hour (§4.1), `apndix_seatsa` = status
seat assignment (§5.3). Keduanya dibaca setiap query, tanpa cache.

Route yang belum punya region di `apndix_provnc` muncul tanpa region di data flight, jadi perlu
diisi lewat master REGION.

---

## 8. Download CSV

- Download memakai filter yang sama dengan tabel di layar.
- Collection besar di-stream per dokumen. Kalau terputus di tengah, baris terakhir berisi
  keterangan error supaya user tahu file tidak lengkap.
- Role `RLE:TESTING:ALL:DOWNLOAD:NONE`: header kolom + baris `USER TESTING: tidak bisa download data asli`,
  dan data asli tidak di-query.

---

## 9. Performa (tanpa cache)

- `psglst_psgsmr` di DB lokal **hanya punya index `_id`**. Index di produksi perlu dicek. Yang
  disarankan (dibuat oleh admin DB, bukan dari aplikasi):
  `db.psglst_psgsmr.createIndex({flstat: 1, datefl: -1})`.
  Tambahan sesuai filter yang sering dipakai: `{airlfl:1, datefl:-1}` dan `{provnc:1, datefl:-1}`.
- Filter **tanggal, status, airline, region, route** di field lama dan di level atas query
  (bukan di dalam `$and` bersama field hitungan), supaya dijalankan sebelum proyeksi.
- Hindari `$lookup` ke `psglst_psgsmr`. Gabungkan kargo ↔ penumpang di kode lewat `prmkey`.
- Query yang tidak saling bergantung dijalankan paralel (mis. kargo + penumpang, daftar route +
  insight).
- Total paginasi pakai `countDocuments` di field lama kalau semua filter bisa diterjemahkan.
- Acuan kecepatan icda-4.0 (lokal, ±245 rb record/12 bulan): insight 0,3–0,5 dtk, per flight number
  1 bulan ±1 dtk, trend 12 bulan ±4 dtk.

---

## 10. Checklist implementasi

- [ ] Koneksi ke DB `icda`, tidak menyentuh `icda_7`/`icda_4`.
- [ ] Layer terjemahan field aplikasi ↔ field lama (§4.1), termasuk filter role.
- [ ] Default `flstat = PDC` untuk data flight.
- [ ] Revenue = NTA + YQ + YR; cost = cost/hour × flight hour dengan fallback `apndix_costph`.
- [ ] Seat dari `seatcn` dijumlah semua angkanya.
- [ ] Flight number operating = join, kalau kosong marketing.
- [ ] Penggabungan penerbangan fisik untuk semua agregat (§4.3), uji: Oktober 2026 → 30.167
      penerbangan, flight hour 56.802,56, pax & revenue sama dengan jumlah record.
- [ ] Rasio dihitung ulang dari total.
- [ ] Filter role `in`/`out` (+ `regex` untuk format), `All` = tanpa batasan, field selain region/airline/departure/route ditolak.
- [ ] Hak akses efektif sesuai §3.7, `SUPER` = semua.
- [ ] Master data: satu record per prmkey, `hstory` `YYMMDD@<nilai>` dipisah `|`, `datend`,
      `updtby`, tipe sama persis.
- [ ] Detail: tanggal wajib, maks 31 hari, field turunan §5.3.
- [ ] Kargo ditempel lewat `primary_key`, kolom kargo hanya untuk yang punya permit kargo.
- [ ] Regex input user di-escape.
- [ ] Tidak menulis ke `psglst_*` dan tidak mengubah struktur collection lama.
