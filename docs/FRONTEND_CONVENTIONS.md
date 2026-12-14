# Konvensi frontend (sejak 2026-12-04)

Berlaku untuk semua modul di `frontend/app/private/*` (Flight, Users, Master).

## 1. Path = halaman, query = keadaan

| Jenis | Tempat | Contoh |
|---|---|---|
| Halaman / dataset (apa yang dilihat) | **path** | `/private/flight`, `/private/flight/cargo`, `/private/user/roles`, `/private/master/mileage` |
| Filter, tanggal, cari, sort, halaman tabel (bagaimana melihatnya) | **query** | `?d=2026-12-03&al=JT`, `?search=…&page=2`, `?issue=1` |
| Lompat ke bagian di halaman yang sama | **hash** | `#insight`, `#aggregates` |

- Akses dicek di server per route. Route yang tidak boleh dibuka dialihkan ke halaman induk
  (`/private/user`, `/private/master`).
- Link lama dialihkan otomatis: `/private/user?config=<tab>` → `/private/user/<tab>`,
  `/private/master?table=<SUB>` → `/private/master/<sub>`.
- Server action memanggil `revalidatePath("/private/<modul>", "layout")` supaya semua sub-halaman
  ikut segar.

## 2. Struktur modul

```
app/private/<modul>/
  layout.tsx            header modul
  page.tsx              overview / halaman utama
  <sub>/page.tsx        halaman per sub ([param] kalau daftarnya dinamis)
  loading.tsx           berlaku juga untuk sub-halaman
  handlers/<modul>.ts   fetch server (apiGet) + action.ts (server action)
  models/<modul>.ts     tipe
  ui/<bagian>/...       komponen client
```

- Jangan menamai file komponen `page.tsx` / `layout.tsx` di dalam `ui/` (Next menganggapnya route).
- Fetch server selalu lewat `apiGet<T>(path, params)` dari `lib/api.ts` → `{ data } | { data: null, error }`.
  Daftar berhalaman memakai tipe `Paged<T>` (`{ data: T[]; total }`).

## 3. Komponen bersama (`frontend/assets`)

| Komponen | Untuk |
|---|---|
| `AssetPageCards` (`pagecards.tsx`) | Kartu pemilih halaman (link): ikon, chip status, angka, angka pendukung, footer. Opsi `exact` (overview) dan `lead` (kartu utama melebar di mobile supaya grid genap) |
| `AssetLinkSegment` (`segmented.tsx`) | Navigasi link bergaya segmented (Ticket ⇄ Cargo, bagian halaman) |
| `AssetDataTable` (`table.tsx`) | Tabel: header sticky, kolom pertama & aksi sticky, sort (+ sort baris kedua), klik baris, kartu di mobile |
| `AssetToolbar`, `AssetCreateButton` (`toolbar.tsx`) | Kotak cari (400 ms), kontrol tambahan, chip filter aktif (×), aksi kanan |
| `AssetPanel`, `AssetSegment`, `AssetBarList`, `AssetTabbedList`, `ASSET_CHIP` (`panel.tsx`) | Panel berjudul, pilihan bertombol, daftar batang berperingkat, panel bertab |
| `AssetKpi`, `AssetFacts` (`kpi.tsx`), `AssetStatus` (`status.tsx`) | Kartu KPI, angka pendukung, chip status |
| `AssetCell` (`cell.tsx`) | Format satu sel berdasarkan nama kolom (status, daftar, angka) |

Komponen chart khusus Flight (delta, komposisi, tooltip, gradasi, legenda) tetap di
`app/private/flight/ui/revenue/parts.tsx`.

## 4. Aturan state React

Jangan menyalin prop ke state di dalam `useEffect` (lint `react-hooks/set-state-in-effect`).
Kalau state harus di-reset saat prop berubah, pakai pola "derive from props":

```tsx
const [seen, seenSet] = useState(prop);
if (prop !== seen) {
  seenSet(prop);
  valueSet(initialFrom(prop));
}
```

Nilai yang bisa dihitung dari prop (label, daftar hasil cari) dihitung langsung, bukan disimpan di state.

## Kolom isian: satu bentuk (`assets/field.tsx`)

Semua kolom isian di semua halaman (teks, angka, tanggal, password, email, select, cari, textarea) memakai
bentuk yang sama:

- Kotak `FIELD_BOX`: putih, `rounded-lg`, `ring-1 ring-slate-200`, tinggi `FIELD_H` (`h-9`, satu ukuran di
  mobile & desktop), cincin biru saat fokus, otomatis abu-abu kalau kontrolnya `disabled`.
- **Ikon di kiri selalu ada.** Default per jenis (`FieldKind`: text, number, date, password, email, search,
  select); beri ikon sendiri kalau ada yang lebih jelas (Plane, Route, Tag, ...).
- Nilai `text-sm font-medium`; placeholder abu-abu biasa. **Tidak ada label melayang.**
- Label: di **form** di atas kotak (`label`, `FIELD_LABEL` text-xs semibold); di **toolbar** sebagai awalan di
  dalam kotak (`prefix`).
- Komponen: `AssetField` (bungkus `<input>/<select>/<textarea>` dengan `FIELD_TEXT`), `AssetInput` /
  `AssetSelect` (`assets/input.tsx`, sudah memakai bentuk ini; `titleInput` = placeholder), `AssetSearchBox`,
  `AssetFilterSelect`, `AssetGroupPicker`, `DateField` (Process). Jangan menulis kelas input sendiri.

## Toolbar & filter: rata tengah, label di dalam

- Semua kontrol dan tombol di baris toolbar setinggi `FIELD_H`; grup segmented `min-h-9` dengan tombol
  `flex items-center` (bukan `py-*`), teks tombol `text-xs`.
- `AssetToolbar` (rata tengah): baris 1 hanya kotak cari (tombol di sebelahnya terbaca seperti "submit");
  baris 2 filter & tampilan, lalu garis pemisah dan aksi (Create / Upload / CSV); baris 3 chip filter aktif ×.
  Urutan filter: rentang → pengelompokan → filter data → sort → tampilan kolom.
- Form cari dengan tombol submit (Detail): baris isian, lalu [Search] [Reset] | [Download] [Upload fixes].
- `AssetSegment` `showLabel` untuk awalan; `AssetFilterSelect` `highlight` = biru kalau bukan "All ...".
- Baris yang membungkus: `flex flex-wrap items-center justify-center gap-2` (bukan `items-end` + `pt-6`).

## Pilihan panjang: `AssetGroupPicker` (`assets/picker.tsx`)

Untuk memilih satu dari banyak pilihan (lebih dari 4), jangan pakai deretan tombol segmented yang melipat atau
`<select>` polos. Pakai `AssetGroupPicker`: tombol berisi pilihan aktif + badge, daftar berkelompok dengan
deskripsi singkat dan badge jumlah (`count`, `countLabel`, `tone` alert/warn/plain; `null` = sedang dihitung).
Keyboard (panah, Home/End, Enter, Esc) dan klik di luar sudah ditangani. 4 pilihan atau kurang otomatis tampil
sebagai segmented. Dipakai di: format Detail (`flight/ui/detail/formats.tsx`, jumlah dari
`/flight/detail-format-counts`), tab kasus Manifest (`flight/ui/manifest/tabs.tsx`, "to check" dari
`/flight/manifest-tab-counts`), tabel Master, dan Group by Aggregates.

Tombolnya bergaya toolbar (label = awalan di dalam tombol). Untuk pemilih utama halaman di filter bar flight
pakai prop `lead` di `FlightFilterBar` (mis. Manifest case, sejajar posisi Region di Revenue). Di mobile
`lead` tampil sebagai baris sendiri yang selalu terlihat.

Daftar pilihannya dirender ke `<body>` (`AssetPortal`, `fixed z-40`) dan mengikuti tombol saat scroll/resize,
jadi aman ditaruh di dalam induk yang `overflow` (mis. toolbar `AssetLayoutScrolly`) tanpa terpotong.

Halaman flight (Revenue, Cargo, Manifest) tidak memakai navigasi seksi (Insight / Aggregates / Detail) di
bawah header: urutan halaman sudah dari ringkas ke rinci.

## Upload CSV: `AssetUploadPanel` (`assets/upload.tsx`)

Semua upload CSV memakai satu panel: 3 langkah bernomor (download / isi / upload), catatan efek (`info`), pilih
file, Preview, Save, ringkasan, tabel baris ditolak, peringatan nilai tidak wajar + centang konfirmasi, dan alasan
tombol Save mati tertulis (bukan hanya tooltip). Halaman hanya mengirim `run(file, save, confirm)` dan
`describe(data)` (ringkasan, jumlah perubahan, baris ditolak, peringatan, tabel khusus di `details`), plus
`controls` / `resetKey` kalau perlu pilihan tambahan (mis. Date order di Master). Tombol upload diletakkan di
samping tombol Download / Template, karena alurnya satu rangkaian. Dipakai di: Master Charter / Join Flight,
Upload fixes (Revenue / Manifest Error), sheet Surcharge.
