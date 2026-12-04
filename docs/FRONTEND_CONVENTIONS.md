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
