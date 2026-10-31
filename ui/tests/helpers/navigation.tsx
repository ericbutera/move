import { vi } from "vitest";
import { render } from "@testing-library/react";
import Navigation from "@/components/Navigation";
import { useAuth } from "@/lib/auth";
import { authUserFactory } from "../fixtures";
import { authState } from "./auth";

vi.mock("@/lib/auth", () => ({ useAuth: vi.fn() }));
vi.mock("next/link", async () => ({
  default: (await import("./ui")).TestLink,
}));
vi.mock("@/components/ThemeToggle", () => ({
  default: () => <button type="button">Theme</button>,
}));

export function renderNavigation() {
  vi.mocked(useAuth).mockReturnValue(authState(authUserFactory.build()));
  return render(<Navigation />);
}
