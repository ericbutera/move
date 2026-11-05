"use client";

import { useThemePreference } from "@/lib/useThemePreference";

export default function ThemeToggle({ onChange }: { onChange?: () => void }) {
  const { theme, setTheme } = useThemePreference();
  const nextTheme = theme === "dark" ? "light" : "dark";
  return (
    <label className="flex w-full cursor-pointer items-center justify-between gap-3">
      <span>Theme: {theme === "dark" ? "Dark mode" : "Light mode"}</span>
      <input
        type="checkbox"
        value="dark"
        className="toggle toggle-sm theme-controller"
        checked={theme === "dark"}
        aria-label={`Switch to ${nextTheme} mode`}
        title={`Switch to ${nextTheme} mode`}
        onChange={(event) => {
          setTheme(event.target.checked ? "dark" : "light");
          onChange?.();
        }}
      />
    </label>
  );
}
