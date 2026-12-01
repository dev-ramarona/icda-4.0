"use server";

import { clearAllToken } from "./session";

// Server action logout, satu-satunya fungsi session yang boleh dipanggil client
export async function ActionLogout() {
  await clearAllToken();
}
