import { fireEvent, screen, waitFor } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import ThemeToggle from "../ThemeToggle";
import { renderWithTheme } from "../../tests/helpers/providers";
import { THEME_STORAGE_KEY } from "../../lib/theme";

describe("theme selection", () => {
  it("applies and stores the rider's selected dark theme", async () => {
    renderWithTheme(<ThemeToggle />);
    const toggle = screen.getByRole("checkbox", {
      name: "Switch to dark mode",
    });
    fireEvent.click(toggle);

    await waitFor(() =>
      expect(localStorage.getItem(THEME_STORAGE_KEY)).toBe("dark"),
    );
    expect(document.documentElement).toHaveAttribute("data-theme", "dark");
    expect(document.documentElement.style.colorScheme).toBe("dark");
    expect(
      screen.getByRole("checkbox", { name: "Switch to light mode" }),
    ).toBeChecked();
  });
});
