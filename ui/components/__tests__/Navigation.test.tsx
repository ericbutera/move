import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import Navigation from "../Navigation";
import { GATEWAY_LOGIN_PATH, GATEWAY_LOGOUT_PATH } from "../../lib/authRoutes";

import { authUserFactory } from "../../tests/fixtures";
import type { SignedInUser } from "../../tests/fixtures/auth";
import { authState } from "../../tests/helpers/auth";

const mocks = vi.hoisted(() => ({ current: vi.fn() }));
vi.mock("../../lib/auth", () => ({
  useAuth: mocks.current,
}));
vi.mock("next/link", async () => ({
  default: (await import("../../tests/helpers/ui")).TestLink,
}));
vi.mock("../ThemeToggle", () => ({
  default: () => <button type="button">Theme</button>,
}));

let user: SignedInUser;

beforeEach(() => {
  vi.clearAllMocks();
  user = authUserFactory.build();
  mocks.current.mockReturnValue(authState(user));
});

describe("Move navigation", () => {
  it("shows the signed-in identity", () => {
    render(<Navigation />);
    expect(screen.getByText(user.name ?? user.email)).toBeInTheDocument();
  });
  it("offers sign-in for a visitor", () => {
    mocks.current.mockReturnValue(authState(null));
    render(<Navigation />);
    expect(screen.getByRole("link", { name: "Sign in" })).toHaveAttribute(
      "href",
      GATEWAY_LOGIN_PATH,
    );
  });
  it("links sign-out to the auth gateway", () => {
    render(<Navigation />);
    expect(screen.getByRole("link", { name: "Sign out" })).toHaveAttribute(
      "href",
      GATEWAY_LOGOUT_PATH,
    );
  });
});
