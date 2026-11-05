import { NextResponse, type NextRequest } from "next/server";
import { hasForwardedSession } from "./lib/forwardedSession";
import { isPublicPage } from "./lib/routeAccess";

export function proxy(request: NextRequest) {
  if (
    !isPublicPage(request.nextUrl.pathname) &&
    !hasForwardedSession(request.headers)
  ) {
    return NextResponse.redirect(new URL("/login", request.url));
  }
  return NextResponse.next();
}

export const config = {
  matcher: ["/((?!api/|oauth2/|_next/|health$|ready$|.*\\..*).*)"],
};
