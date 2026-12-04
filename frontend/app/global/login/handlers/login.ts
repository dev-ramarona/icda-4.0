"use server";

import { headers } from "next/headers";
import { redirect } from "next/navigation";
import { backendFetch } from "@/lib/backend";
import {
  setSessionCookies,
  TokenPair,
  verifyAccessToken,
} from "@/lib/session";

export type LoginState = {
  error?: string;
};

// Login action
export async function HandlerLogin(
  _prevState: LoginState,
  formData: FormData,
): Promise<LoginState> {
  const username = String(formData.get("username") ?? "").trim();
  const password = String(formData.get("password") ?? "");
  if (!username || !password)
    return { error: "username dan password wajib diisi" };

  // Teruskan IP user supaya rate limit backend per user, bukan per server Next
  const reqHeaders = await headers();
  const clientIp =
    reqHeaders.get("x-forwarded-for")?.split(",")[0].trim() ||
    reqHeaders.get("x-real-ip") ||
    undefined;

  const res = await backendFetch<TokenPair & { error?: string }>(
    "/icda/v1/user/login",
    { method: "POST", body: { username, password }, clientIp },
  );
  if (!res.ok) {
    if (res.status == 0) return { error: "Server offline" };
    if (res.status == 429)
      return { error: "Terlalu banyak percobaan, coba lagi sebentar lagi" };
    return { error: res.data.error ?? "Username atau password salah" };
  }
  await setSessionCookies(res.data);
  // Akun passive wajib ganti password dulu
  const claims = await verifyAccessToken(res.data.access_token);
  redirect(claims.mustchange ? "/private/password" : "/private");
}
