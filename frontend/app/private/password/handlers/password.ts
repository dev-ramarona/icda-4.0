"use server";

import { redirect } from "next/navigation";
import { headers } from "next/headers";
import { backendFetch } from "@/lib/backend";
import { getAccessToken, setSessionCookies, TokenPair } from "@/lib/session";

export type PasswordState = {
  error?: string;
};

// Ganti password sendiri. Berhasil = akun active, token baru disimpan.
export async function ActionPassword(
  _prevState: PasswordState,
  formData: FormData,
): Promise<PasswordState> {
  const passwordOld = String(formData.get("password_old") ?? "");
  const passwordNew = String(formData.get("password_new") ?? "");
  const passwordConfirm = String(formData.get("password_confirm") ?? "");
  if (!passwordOld || !passwordNew || !passwordConfirm)
    return { error: "Semua field wajib diisi" };
  if (passwordNew.length < 8)
    return { error: "Password baru minimal 8 karakter" };
  if (passwordNew !== passwordConfirm)
    return { error: "Konfirmasi password baru tidak sama" };
  if (passwordNew === passwordOld)
    return { error: "Password baru harus berbeda dari password lama" };

  // Teruskan IP user untuk rate limit backend
  const reqHeaders = await headers();
  const clientIp =
    reqHeaders.get("x-forwarded-for")?.split(",")[0].trim() ||
    reqHeaders.get("x-real-ip") ||
    undefined;

  const res = await backendFetch<TokenPair & { error?: string }>(
    "/icda/v1/user/password",
    {
      method: "POST",
      accessToken: await getAccessToken(),
      body: { password_old: passwordOld, password_new: passwordNew },
      clientIp,
    },
  );
  if (!res.ok) {
    if (res.status == 0) return { error: "Server offline" };
    if (res.status == 401) return { error: "Sesi habis, silakan login ulang" };
    if (res.status == 429)
      return { error: "Terlalu banyak percobaan, coba lagi sebentar lagi" };
    return { error: res.data.error ?? "Gagal mengganti password" };
  }
  await setSessionCookies(res.data);
  redirect("/private");
}
