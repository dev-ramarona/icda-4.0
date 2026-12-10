import { redirect } from "next/navigation";

// Baru ada satu proses, langsung ke halamannya
export default function Page() {
  redirect("/private/process/psglst");
}
