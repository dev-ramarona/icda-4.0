// Modul ini HANYA untuk server. Jangan pakai "use server" di sini: dengan
// "use server" semua fungsi (termasuk getAccessToken) menjadi server action
// yang bisa dipanggil dari browser, sehingga cookie httpOnly bisa dibaca JS.
// Aksi logout untuk client ada di lib/logout.ts.
import "server-only";
import { menuClaimType } from "@/app/private/user/models/model";
import { jwtVerify } from "jose";
import { cookies, headers } from "next/headers";
import {
  ACCESS_COOKIE,
  accessCookieChunks,
  accessCookieStale,
  cookieSecure,
  readAccessCookie,
} from "./cookie";
import { redirect } from "next/navigation";
import { inflateRawSync } from "node:zlib";

// Model get refresh token
export interface TokenPair {
  access_token: string;
  refresh_token: string;
  expires_in: number;
}

// Store cookies
export async function setSessionCookies(tokens: TokenPair) {
  const store = await cookies();
  const secure = cookieSecure((await headers()).get("x-forwarded-proto"));
  // Token besar dipecah ke beberapa cookie (lihat lib/cookie.ts)
  const chunks = accessCookieChunks(tokens.access_token);
  chunks.forEach(({ name, value }) =>
    store.set(name, value, {
      httpOnly: true,
      secure,
      sameSite: "strict",
      path: "/",
      maxAge: tokens.expires_in,
    }),
  );
  accessCookieStale(chunks.length).forEach((name) => {
    if (store.has(name)) store.delete(name);
  });

  store.set("refresh_token", tokens.refresh_token, {
    httpOnly: true,
    secure,
    sameSite: "strict",
    path: "/",
    maxAge: 60 * 60 * 24 * 7,
  });
}

export type payloadJWT = {
  username: string;
  namefull: string;
  formatkey: string[];
  permitkey: string[];
  menus: menuClaimType[];
  role: string;
  mustchange?: boolean; // akun passive: wajib ganti password
  exp: number;
};

// Clear cookies
export async function clearAllToken() {
  const store = await cookies();
  store.delete(ACCESS_COOKIE);
  accessCookieStale(1).forEach((name) => {
    if (store.has(name)) store.delete(name);
  });
  store.delete("refresh_token");
  redirect("/global/login");
}

// Get cookies
export async function getAccessToken() {
  const store = await cookies();
  return readAccessCookie((name) => store.get(name)?.value);
}

// Get cookies
export async function getRefreshToken() {
  const store = await cookies();
  return store.get("refresh_token")?.value ?? "";
}

// Buka claim "pack": base64url -> inflate (deflate raw) -> JSON
function unpackClaims(pack: string) {
  const raw = inflateRawSync(Buffer.from(pack, "base64url"), {
    maxOutputLength: 1 << 20, // pengaman; isi asli hanya beberapa KB
  });
  return JSON.parse(raw.toString("utf8")) as Pick<
    payloadJWT,
    "formatkey" | "permitkey" | "menus"
  >;
}

// Verify and breakdown token
export async function verifyAccessToken(token: string) {
  const accessSecretKey = new TextEncoder().encode(
    process.env.JWT_ACCESS_SECRET,
  );
  try {
    const { payload } = await jwtVerify(token, accessSecretKey);
    // Format, permit, dan menu dikompres di claim "pack" (lihat backend
    // utilUser.packClaims) supaya token tetap kecil. Token lama tanpa
    // pack masih dibaca dari field biasa.
    const { pack, ...rest } = payload as payloadJWT & { pack?: string };
    const data: payloadJWT = pack ? { ...rest, ...unpackClaims(pack) } : rest;
    // Token lama (sebelum format icda_7) belum punya menus
    return {
      ...data,
      menus: data.menus ?? [],
      permitkey: data.permitkey ?? [],
    };
  } catch {
    const payload: payloadJWT = {
      username: "",
      namefull: "",
      formatkey: [""],
      permitkey: [""],
      menus: [],
      role: "",
      exp: 0,
    };
    return payload;
  }
}
