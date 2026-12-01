import { jwtVerify } from "jose";
import { backendFetch } from "./lib/backend";
import { NextRequest, NextResponse } from "next/server";
import type { TokenPair } from "./lib/session";
import {
  accessCookieChunks,
  accessCookieStale,
  cookieSecure,
  readAccessCookie,
} from "./lib/cookie";

// Function async validation token
async function checkAccessToken(token: string | undefined) {
  const accessSecretKey = new TextEncoder().encode(
    process.env.JWT_ACCESS_SECRET,
  );
  if (!token) return false;
  try {
    await jwtVerify(token, accessSecretKey);
    return true;
  } catch {
    return false;
  }
}

// Function get refresh token
async function getRefreshTokens(
  refreshToken: string,
): Promise<TokenPair | null> {
  const refreshTokenJson = { refresh_token: refreshToken };
  const res = await backendFetch<TokenPair & { error?: string }>(
    "/icda/v1/user/refresh",
    { method: "POST", body: refreshTokenJson },
  );
  if (!res.ok || res.status == 0) return null;
  return res.data;
}

// Middleware
export async function middleware(req: NextRequest) {
  // next if url or domain not in scope protected
  const { pathname } = req.nextUrl;
  const isProtected = ["/private"].some((p) => pathname.startsWith(p));
  if (!isProtected) return NextResponse.next();

  // next if access token valid
  const accessToken = readAccessCookie((name) => req.cookies.get(name)?.value);
  if (await checkAccessToken(accessToken)) return NextResponse.next();

  // Process refresh token
  const refreshToken = req.cookies.get("refresh_token")?.value;
  if (refreshToken) {
    const tokens = await getRefreshTokens(refreshToken);
    if (tokens) {
      // Updete header cookie token for first trigger
      // Token besar dipecah ke beberapa cookie (lihat lib/cookie.ts)
      const chunks = accessCookieChunks(tokens.access_token);
      const newAccessToken = chunks
        .map(({ name, value }) => `${name}=${value}`)
        .join("; ");
      const newRefreshToken = `refresh_token=${tokens.refresh_token}`;
      const requestHeaders = new Headers(req.headers);
      requestHeaders.set("cookie", `${newAccessToken}; ${newRefreshToken}`);
      const res = NextResponse.next({ request: { headers: requestHeaders } });

      // Updete header cookie token for next trigger
      const secure = cookieSecure(req.headers.get("x-forwarded-proto"));
      chunks.forEach(({ name, value }) =>
        res.cookies.set(name, value, {
          httpOnly: true,
          secure,
          sameSite: "strict",
          path: "/",
          maxAge: tokens.expires_in,
        }),
      );
      accessCookieStale(chunks.length).forEach((name) => {
        if (req.cookies.has(name)) res.cookies.delete(name);
      });
      res.cookies.set("refresh_token", tokens.refresh_token, {
        httpOnly: true,
        secure,
        sameSite: "strict",
        path: "/",
        maxAge: 60 * 60 * 24 * 7,
      });
      return res;
    }
  }

  // Redirect to login page
  return NextResponse.redirect(new URL("/global/login", req.url));
}

// Middleware hanya berjalan pada folder private
export const config = {
  matcher: ["/private/:path*"],
};
