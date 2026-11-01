import { expect, it } from "vitest";
import { screen } from "@testing-library/react";
import { authUserFactory } from "@/tests/fixtures/auth";
import {
  renderPersonalPage,
  openSignedOutPage,
  renderPendingPage,
} from "@/tests/helpers/routeAccess";

it("opens personal routes for the authenticated account", async () => {
  renderPersonalPage(authUserFactory.build());
  expect(await screen.findByText("Personal page")).toBeVisible();
});

it.each([
  "/account",
  "/activities",
  "/upload",
  "/uploads",
  "/uploads/synthetic",
  "/new-personal-page",
  "/login/private",
])("requires sign-in before opening %s", (pathname) => {
  expect(openSignedOutPage(pathname)).toThrow("Redirect to /login");
});

it("withholds personal content while identity is loading", () => {
  renderPendingPage();
  expect(screen.queryByText("Page content")).not.toBeInTheDocument();
});

it.each(["/", "/login", "/logout"])(
  "opens public %s without waiting for identity",
  (pathname) => {
    renderPendingPage(pathname);
    expect(screen.getByText("Page content")).toBeVisible();
  },
);
