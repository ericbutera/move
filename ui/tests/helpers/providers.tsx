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
