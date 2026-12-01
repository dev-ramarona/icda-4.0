import Info from "./info";

export default async function FetchInfo({
  verifyPermit,
}: {
  verifyPermit?: boolean;
}) {
  // Sebelumnya komponen ini memanggil GroupInsight + ListAgregates tetapi
  // hasilnya tidak dipakai, sehingga query insight (berat) jalan 2x per load.
  // Tambahkan fetch di sini kalau tabel log sudah siap dipakai.
  if (verifyPermit) return null;
  return <Info arrayObj={[]} />;
}
