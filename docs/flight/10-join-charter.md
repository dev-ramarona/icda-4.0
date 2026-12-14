# Join Flight & Charter (Master)

Halaman **Master → Join Flight** (`apndix_fljoin`) dan **Master → Charter** (`apndix_chrter`).

## Siapa yang boleh mengubah

- Isi dan ubah lewat form: permit `PMT:MASTER:<SUB>:DATA:CREATE` / `UPDATE` (`<SUB>` = `JOINFLIGHT` / `CHARTER`).
- Remove (hapus baris): permit `UPDATE`.
- Upload CSV: butuh **CREATE dan UPDATE** sekaligus (upload bisa menambah dan menimpa).
- Keputusan 2026-12-14: hanya role `RLE:REVENUE:ALL:DOWNLOAD:NONE` yang diberi CREATE/UPDATE kedua tabel ini
  (plus SUPER). Role lain cukup VIEW/DOWNLOAD. Diatur lewat data role, bukan kode.

## Join Flight

- Satu baris = satu flight + departure + tanggal yang digabung ke flight lain (`flnbjn`, "Join to flight").
  Flight induknya sendiri juga ditulis dengan `flnbjn` = nomor flight-nya (status ORG di web lama).
- **Simpan = ikut mengubah data penumpang.** Setelah baris dibuat/diubah (form atau upload), `flnbjn` diisi di
  semua `psglst_psgdtl` dengan airline + flight + departure + tanggal yang sama, dan di `psglst_psgsmr`
  (prmkey sama). Sama dengan upload Join Flight web lama. Jadi tanggal lama (lebih dari H-4, yang tidak bisa
  diproses ulang) juga benar. Revenue mengelompokkan flight memakai `flnbjn` ini.
- Proses passenger list juga membaca `apndix_fljoin` untuk tanggal yang sedang diproses.
- Nomor flight disimpan tanpa nol di depan (`0940` → `940`), sama dengan psgdtl.
- Index `prmkey` di `psglst_psgsmr` dibuat otomatis saat backend start (dulu hanya `_id`).

## Charter

Satu baris = satu flight charter (airline + flight + rute + tanggal). Sama dengan web lama, flight di daftar
ini ikut diubah di data penumpang (logika di `backend/main/process/apndix/function/chrter.go`):

| Koleksi | Filter | Diubah |
|---|---|---|
| `psglst_psgdtl` | airline + flight + rute + tanggal | `provnc` = `REG Charter`; `ntaffl`, `ntafvc`, `yqtxfl`, `yqtxvc`, `yrtxfl`, `yrtxvc` = 0 |
| `psglst_psgsmr` | airline + flight + departure (awal rute) + tanggal | `provnc` = `REG Charter`; `totnta`, `tottyq`, `tottyr` = 0 |

- **`isitct` tidak diubah.** Itu penanda per penumpang (satu flight bisa berisi penumpang reguler dan
  charter), bukan dari daftar ini.
- **Bisa dikembalikan.** Sebelum diubah, nilai asli disimpan di field `ctbkup` dokumen yang sama (web lama
  tidak membacanya). Simpan dua kali tidak menimpa cadangan. Kalau key charter dikoreksi (flight / rute /
  tanggal diganti), flight lama dikembalikan dari `ctbkup` lalu `ctbkup` dihapus.
- **Proses ulang tanggal itu** (psglst) menulis region & fare dari Sabre lagi; setelah proses, semua charter
  tanggal itu ditandai lagi otomatis dan cadangannya diperbarui dengan nilai hasil proses.
- Summary Manifest flight itu dibangun ulang di belakang setelah simpan (satu antrean).
- Catatan: kalau rute memang dipetakan ke `REG Charter` di Master → Region lalu tanggalnya diproses ulang,
  cadangan lama dipertahankan (tidak bisa dibedakan dari baris yang sudah ditandai).
- Data dengan `isitct = CT` yang tidak ada di daftar Charter tidak disentuh.

## Remove (hapus baris)

Tombol **Remove** di tabel Charter dan Join Flight (permit UPDATE, sama dengan yang boleh mengubah), dengan
konfirmasi. Data penumpang dikembalikan **dulu**, baru barisnya dihapus; kalau pengembalian gagal, baris tidak
dihapus supaya bisa dicoba lagi.

- Charter: flight dikembalikan dari `ctbkup` (region + fare/tax asli), summary Manifest dibangun ulang.
- Join Flight: `flnbjn` flight itu dihapus lagi dari psgdtl & psgsmr (kembali tanpa join).
- Tercatat di activity log sebagai `DELETE MASTER <SUB>` berisi semua nilai baris yang dihapus.
- Endpoint: `POST /icda/v1/master/delete/:sub` body `{"id": "<_id>"}`.

## Upload CSV

1. **Template**: CSV berisi header kolom + satu baris contoh (tanggal `YYYY-MM-DD`).
   Excel mengubah format tanggal sesuai pengaturan regional komputer, jadi upload menerima:
   `2026-12-13`, `2026/12/13`, `261213`, `13-Dec-26`, `13 Dec 2026`, `Dec 13, 2026`, nomor seri Excel
   (`46369`), dan `13/12/2026` / `12/13/2026` (juga pemisah `-` `.`, tahun 2 digit, jam di belakang).
   Untuk bentuk angka/angka/tahun, urutan hari-bulan dipilih di panel (**Date order**): Auto = dilihat dari
   semua tanggal di file (ada angka pertama > 12 → hari/bulan, angka kedua > 12 → bulan/hari). Kalau semua
   <= 12 (mis. `05/12/2026`) atau file mencampur dua urutan, upload menolak dan meminta user memilih.
   Preview menampilkan tanggal sebagai `13 Dec 2026` supaya bisa dicek sebelum simpan.
2. **Upload → Preview**: baris baru / diubah / sama / ditolak (+ alasan per baris). Aturan sama dengan form.
3. **Save**: hanya kalau tidak ada baris ditolak. Baris dicocokkan lewat key (prmkey); key sama = nilai
   disimpan menimpa (riwayat tetap mengikuti aturan tabel). Maks 5 MB / 5.000 baris.
4. Join Flight: setelah simpan, semua baris di file (termasuk yang tidak berubah) disinkron ke data
   penumpang. Jadi **Download → Upload ulang file yang sama** = sinkron ulang, mis. untuk data Join Flight
   yang diisi sebelum fitur ini ada.

Endpoint: `GET /icda/v1/master/template/:sub`, `POST /icda/v1/master/upload/:sub?save=0|1` (multipart `file`).
Charter: setelah simpan, semua baris di file ikut ditandai (idempoten). Tercatat di activity log sebagai `CREATE MASTER <SUB>` dengan nama file dan jumlah baris.
