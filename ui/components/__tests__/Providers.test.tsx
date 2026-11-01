import { screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { GATEWAY_LOGIN_PATH } from "@/lib/authRoutes";
import { renderSignIn } from "@/tests/helpers/providers";
import { appConfigFactory } from "@/tests/fixtures/config";

vi.mock("next/navigation", () => ({
  useSearchParams: () => new URLSearchParams(),
  usePathname: () => "/login",
}));

it("offers sign-in through the configured auth gateway", async () => {
  renderSignIn();
  expect(await screen.findByRole("link", { name: "Continue" })).toHaveAttribute(
    "href",
    GATEWAY_LOGIN_PATH,
  );
});

it("shows the configured login hub name", async () => {
  renderSignIn(appConfigFactory.build({ OIDC_PROVIDER_NAME: "Example Login" }));
  expect(
    await screen.findByRole("link", { name: "Continue with Example Login" }),
  ).toHaveAttribute("href", GATEWAY_LOGIN_PATH);
});
