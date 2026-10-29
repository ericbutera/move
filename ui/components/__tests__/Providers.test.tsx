import { screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import OIDCSignIn from "../auth/OIDCSignIn";
import { GATEWAY_LOGIN_PATH } from "../../lib/authRoutes";
import { renderWithProviders } from "../../tests/helpers/providers";
import { mockJsonFetch } from "../../tests/helpers/http";
import { appConfigFactory } from "../../tests/fixtures/config";
vi.mock("next/navigation", () => ({
  useSearchParams: () => new URLSearchParams(),
}));
it("offers generic sign-in through the auth gateway", async () => {
  mockJsonFetch(null);
  renderWithProviders(<OIDCSignIn />);
  expect(await screen.findByRole("link", { name: "Continue" })).toHaveAttribute(
    "href",
    GATEWAY_LOGIN_PATH,
  );
});

it("shows the configured login hub name", async () => {
  mockJsonFetch(null);
  const config = appConfigFactory.build({
    OIDC_PROVIDER_NAME: "Example Login",
  });
  renderWithProviders(<OIDCSignIn />, config);
  expect(
    await screen.findByRole("link", { name: "Continue with Example Login" }),
  ).toHaveAttribute("href", GATEWAY_LOGIN_PATH);
});
