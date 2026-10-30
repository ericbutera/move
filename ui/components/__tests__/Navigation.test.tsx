import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import Navigation from "../Navigation";
import { authUserFactory } from "../../tests/fixtures";
import { authState } from "../../tests/helpers/auth";

const mocks = vi.hoisted(() => ({ current: vi.fn() }));
vi.mock("../../lib/auth", () => ({ useAuth: mocks.current }));
vi.mock("next/link", async () => ({
  default: (await import("../../tests/helpers/ui")).TestLink,
}));
vi.mock("../ThemeToggle", () => ({
  default: () => <button type="button">Theme</button>,
}));

beforeEach(() => {
  vi.clearAllMocks();
  mocks.current.mockReturnValue(authState(authUserFactory.build()));
});

describe("Move navigation", () => {
  it("opens available pages while unfinished destinations stay disabled", () => {
    render(<Navigation />);
    expect(screen.getByRole("link", { name: "Home" })).toHaveAttribute(
      "href",
      "/",
    );
    expect(screen.getByRole("link", { name: "Activities" })).toHaveAttribute(
      "href",
      "/activities",
    );
    expect(
      screen.getByRole("link", { name: "Account", hidden: true }),
    ).toHaveAttribute("href", "/account");
    expect(screen.getByRole("button", { name: "Maps" })).toBeDisabled();
    expect(
      screen.getByRole("button", { name: "Reports", hidden: true }),
    ).toBeDisabled();
  });
});
