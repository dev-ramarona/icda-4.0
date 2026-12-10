import AssetHeader from "@/assets/header";

// Modul Process: menjalankan proses batch (port dari web lama)
export const metadata = { title: "Process" };

export default function Layout({ children }: { children: React.ReactNode }) {
  return (
    <main className="min-h-fit pb-10">
      <AssetHeader
        icon="process"
        crumbs={[{ label: "Process" }]}
        title="Process"
        desc="Run data processing jobs from Sabre into the ICDA database"
        subs={{
          base: "/private/process",
          pages: {
            psglst: {
              title: "Passenger List",
              desc: "Pull flights, passengers, tickets and fares from Sabre for one flight date",
            },
          },
        }}
      />
      {children}
    </main>
  );
}
