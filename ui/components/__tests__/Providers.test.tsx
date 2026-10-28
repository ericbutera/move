import { screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import OIDCSignIn from "../auth/OIDCSignIn";
import { GATEWAY_LOGIN_PATH } from "../../lib/authRoutes";
import { renderWithProviders } from "../../tests/helpers/providers";
import { mockJsonFetch } from "../../tests/helpers/http";
vi.mock("next/navigation", () => ({
  useSearchParams: () => new URLSearchParams(),
}));
it("offers Authentik sign-in through the auth gateway", async () => {
  mockJsonFetch(null);
  renderWithProviders(<OIDCSignIn />);
  expect(
    await screen.findByRole("link", { name: "Continue with Authentik" }),
  ).toHaveAttribute("href", GATEWAY_LOGIN_PATH);
});
