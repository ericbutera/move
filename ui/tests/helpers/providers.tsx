import OIDCSignIn from "@/components/auth/OIDCSignIn";
import { mockJsonFetch } from "./http";
import ThemeToggle from "@/components/ThemeToggle";
import type { ReactElement } from "react";
import Providers from "../../components/Providers";
import ThemeProvider from "../../components/ThemeProvider";
import { appConfigFactory } from "../fixtures/config";
import { createQueryClient, renderServerElement } from "./render";

export function renderWithProviders(
  ui: ReactElement,
  config = appConfigFactory.build(),
) {
  const client = createQueryClient();
  return {
    client,
    ...renderServerElement(
      <Providers client={client} config={config}>
        {ui}
      </Providers>,
    ),
  };
}

export function renderWithTheme(ui: ReactElement) {
  return renderServerElement(<ThemeProvider>{ui}</ThemeProvider>);
}

export function renderThemeToggle() {
  return renderWithTheme(<ThemeToggle />);
}

export function renderSignIn(config = appConfigFactory.build()) {
  mockJsonFetch(null);
  return renderWithProviders(<OIDCSignIn />, config);
}
