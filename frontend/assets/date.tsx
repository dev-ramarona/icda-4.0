// Standar kolom tanggal: klik di mana saja pada kotak langsung membuka
// kalender (bukan hanya ikon kecil bawaan browser). Pasang di onClick
// <input type="date">.

export function openDatePicker(el: HTMLInputElement | null) {
  if (!el || el.disabled || el.readOnly) return;
  try {
    el.showPicker();
  } catch {}
}
