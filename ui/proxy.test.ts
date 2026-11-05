import { expect, it } from "vitest";
import { NextRequest } from "next/server";
import { unstable_doesMiddlewareMatch } from "next/experimental/testing/server";
import { config, proxy } from "./proxy";

function request(path: string, token = "") {
  return new NextRequest("http://localhost:3001" + path, {
    headers: { "x-forwarded-access-token": token },
  });
}

it.each([
  "/activities",
  "/segments/example",
  "/segments/example/race",
  "/account",
])("redirects a protected entry before rendering: %s", (path) => {
  expect(
    unstable_doesMiddlewareMatch({ config, nextConfig: {}, url: path }),
  ).toBe(true);
  const response = proxy(request(path));
  expect(response.status).toBe(307);
  expect(response.headers.get("location")).toBe("http://localhost:3001/login");
});
it.each(["/", "/login", "/logout"])(
  "keeps public pages reachable: %s",
  (path) => {
    expect(proxy(request(path)).headers.get("x-middleware-next")).toBe("1");
  },
);
it("lets the API verify a forwarded session", () => {
  expect(
    proxy(request("/activities", "session-token")).headers.get(
      "x-middleware-next",
    ),
  ).toBe("1");
});
it.each([
  "/health",
  "/ready",
  "/api/auth/identity",
  "/oauth2/start",
  "/_next/static/app.js",
  "/favicon.ico",
])("leaves service and asset requests alone: %s", (url) => {
  expect(unstable_doesMiddlewareMatch({ config, nextConfig: {}, url })).toBe(
    false,
  );
});
