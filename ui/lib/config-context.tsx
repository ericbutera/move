"use client";

import { createContext, useContext, useMemo, type ReactNode } from "react";
import { DEFAULT_CONFIG, parseAppConfig, type AppConfig } from "./config";

const ConfigContext = createContext<AppConfig>(DEFAULT_CONFIG);

export function ConfigProvider({
  initialConfig,
  children,
}: {
  initialConfig: AppConfig;
  children: ReactNode;
}) {
  const config = useMemo(() => parseAppConfig(initialConfig), [initialConfig]);
  return (
    <ConfigContext.Provider value={config}>{children}</ConfigContext.Provider>
  );
}

export function useConfig(): AppConfig {
  return useContext(ConfigContext);
}
