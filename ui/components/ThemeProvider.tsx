"use client";

import { ThemeProvider as NextThemeProvider } from "next-themes";
import type { ReactNode } from "react";
import { THEME_ATTRIBUTE, THEME_STORAGE_KEY } from "@/lib/theme";

export default function ThemeProvider({ children }: { children: ReactNode }) {
  return (
    <NextThemeProvider
      attribute={THEME_ATTRIBUTE}
      storageKey={THEME_STORAGE_KEY}
      defaultTheme="system"
    >
      {children}
    </NextThemeProvider>
  );
}
