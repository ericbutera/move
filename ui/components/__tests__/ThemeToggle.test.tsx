import { fireEvent, screen, waitFor } from "@testing-library/react";
import { expect, it } from "vitest";
import { renderThemeToggle } from "@/tests/helpers/providers";
import { THEME_STORAGE_KEY } from "@/lib/theme";

it("stores the selected dark theme for the next visit", async () => {
  renderThemeToggle();
  fireEvent.click(
    screen.getByRole("checkbox", { name: "Switch to dark mode" }),
  );
  await waitFor(() =>
    expect(localStorage.getItem(THEME_STORAGE_KEY)).toBe("dark"),
  );
});

it("applies the selected dark theme to the page", async () => {
  renderThemeToggle();
  fireEvent.click(
    screen.getByRole("checkbox", { name: "Switch to dark mode" }),
  );
  await waitFor(() =>
    expect(document.documentElement).toHaveAttribute("data-theme", "dark"),
  );
});
