// Runs on the Next.js server before a matching request is handled.
// (Next.js 16 renamed middleware.ts to proxy.ts.)
import { NextResponse, type NextRequest } from "next/server";

const API = process.env.AREA_API_URL ?? "http://localhost:8080";

export async function proxy(req: NextRequest) {
  const { pathname, search } = req.nextUrl;

  // /api/* is forwarded to the HTTP API, so the browser keeps the httpOnly
  // session cookie on this origin. No rule is applied here (G2, G3).
  if (pathname.startsWith("/api/")) {
    return NextResponse.rewrite(new URL(pathname.slice("/api".length) + search, API));
  }

  // Session gate (checkpoint F2): the API says whether the cookie is valid.
  // Without a valid session, the browser gets a redirect, never the page.
  const cookie = req.headers.get("cookie");
  const me = cookie
    ? await fetch(new URL("/me", API), { headers: { cookie }, cache: "no-store" }).catch(() => null)
    : null;
  if (!me?.ok) {
    return NextResponse.redirect(new URL("/login", req.url));
  }
  return NextResponse.next();
}

export const config = {
  matcher: ["/api/:path*", "/dashboard", "/dashboard/:path*"],
};
