// Skala sumbu chart dua sumbu (seperti Excel / Google Sheets):
// - ruang 10% di atas & bawah data, ujung dibulatkan ke kelipatan 1/2/2.5/5;
// - rentang minimal 40% dari nilai terbesar, supaya data yang hampir datar
//   tidak tampak melonjak (MIN_SPAN);
// - data positif semua: tidak dari 0 kecuali perlu, tidak pernah di bawah 0;
//   persen maks 100% kalau datanya tidak lewat 100%;
// - kiri & kanan memakai jumlah garis bantu yang sama, jadi garisnya menyatu;
// - ada nilai minus: kedua sumbu memuat 0 dan garis 0 kiri-kanan sejajar.

export type AxisScale = { domain: [number, number]; ticks: number[] };
export type AxisInput = { values: number[]; unit: string };
type Fit = { start: number; step: number };

// Satuan hitungan (orang, flight): jarak garis minimal 1
const COUNT_UNITS = ["flight", "people"];
const EPS = 1e-9;
// Rentang sumbu minimal = 40% dari nilai terbesar: perubahan kecil tidak
// tampak seperti lonjakan (10% terlalu "spike", 60% terlalu datar)
const MIN_SPAN = 0.4;

const clean = (v: number) => Number(v.toPrecision(12));

// Langkah bulat terkecil >= raw
function niceStep(raw: number, unit: string): number {
  if (!(raw > 0) || !isFinite(raw)) raw = 1;
  const mantissas = unit === "percent" ? [1, 2, 5, 10] : [1, 2, 2.5, 5, 10];
  const mag = Math.pow(10, Math.floor(Math.log10(raw)));
  const m = mantissas.find((x) => x * mag >= raw * (1 - EPS)) ?? 10;
  let step = clean(m * mag);
  if (unit === "percent") step = Math.max(step, 0.01);
  if (COUNT_UNITS.includes(unit)) step = Math.max(step, 1);
  return step;
}

function padded({ values, unit }: AxisInput) {
  const rawMin = Math.min(...values);
  const rawMax = Math.max(...values);
  let mn = rawMin;
  let mx = rawMax;
  const minSpan = Math.max(Math.abs(mn), Math.abs(mx)) * MIN_SPAN || 1;
  if (mx - mn < minSpan) {
    const grow = (minSpan - (mx - mn)) / 2;
    mn -= grow;
    mx += grow;
  }
  const pad = (mx - mn) * 0.1;
  let lo = mn - pad;
  let hi = mx + pad;
  if (rawMin >= 0 && lo < 0) lo = 0;
  if (rawMin < 0 && rawMax <= 0 && hi > 0) hi = 0;
  const capped = unit === "percent" && rawMax <= 1;
  if (capped && hi > 1) hi = 1;
  return { lo, hi, span: mx - mn, capped };
}

// Satu sumbu, n jarak: langkah bulat terkecil yang memuat lo..hi
function fitAxis(
  lo: number,
  hi: number,
  n: number,
  unit: string,
  capped: boolean,
): Fit {
  let step = niceStep((hi - lo) / n, unit);
  for (let guard = 0; guard < 50; guard++) {
    let start = Math.floor(clean(lo / step)) * step;
    if (lo >= 0 && start < 0) start = 0;
    // Persen: geser ke bawah supaya tidak lewat 100%
    if (capped && start + n * step > 1 + EPS)
      start = Math.max(0, Math.ceil(clean(hi / step)) * step - n * step);
    if (start <= lo + EPS && start + n * step >= hi - EPS)
      return { start: clean(start), step };
    step = niceStep(step * 1.0001, unit);
  }
  return { start: clean(lo), step };
}

// n jarak, k di antaranya di bawah 0: garis 0 di posisi yang sama
function fitZero(
  lo: number,
  hi: number,
  n: number,
  k: number,
  unit: string,
): Fit {
  const down = Math.max(0, -lo) / k;
  const up = Math.max(0, hi) / (n - k);
  const step = niceStep(Math.max(down, up) || 1, unit);
  return { start: clean(-k * step), step };
}

const toScale = ({ start, step }: Fit, n: number): AxisScale => {
  const ticks = Array.from({ length: n + 1 }, (_, i) =>
    clean(start + i * step),
  );
  return { domain: [ticks[0], ticks[n]], ticks };
};

export function niceAxes(
  left: AxisInput,
  right: AxisInput | null,
): { left?: AxisScale; right?: AxisScale } {
  const sides = (
    [
      ["left", left],
      ["right", right],
    ] as const
  ).filter(([, a]) => !!a && a.values.length > 0) as [
    "left" | "right",
    AxisInput,
  ][];
  if (!sides.length) return {};
  const ranges = sides.map(([, a]) => padded(a));
  const negative = ranges.some((r) => r.lo < 0);

  let best: { score: number; n: number; fits: Fit[] } | null = null;
  for (const n of [4, 5, 6]) {
    const ks = negative ? Array.from({ length: n - 1 }, (_, i) => i + 1) : [0];
    for (const k of ks) {
      const fits = sides.map(([, a], i) =>
        negative
          ? fitZero(ranges[i].lo, ranges[i].hi, n, k, a.unit)
          : fitAxis(ranges[i].lo, ranges[i].hi, n, a.unit, ranges[i].capped),
      );
      // Skor: seberapa penuh data mengisi tinggi chart (sumbu yang paling
      // kosong yang menentukan); sedikit pinalti untuk garis bantu yang banyak
      const fill = Math.min(
        ...fits.map((f, i) => ranges[i].span / (n * f.step)),
      );
      // Persen lewat 100% (mis. demi garis 0 sejajar) dihindari sebisanya
      const over = fits.some(
        (f, i) => ranges[i].capped && f.start + n * f.step > 1 + EPS,
      );
      const score = fill - n * 0.02 - (over ? 1 : 0);
      if (!best || score > best.score) best = { score, n, fits };
    }
  }
  const out: { left?: AxisScale; right?: AxisScale } = {};
  sides.forEach(([side], i) => (out[side] = toScale(best!.fits[i], best!.n)));
  return out;
}
