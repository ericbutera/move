"use client";

import { QueryClientProvider, type QueryClient } from "@tanstack/react-query";
import type { ReactNode } from "react";
import type { AppConfig } from "../lib/config";
import { ConfigProvider } from "../lib/config-context";
import ErrorNotifications from "./ErrorNotifications";
import UserDataBoundary from "./UserDataBoundary";
import ThemeProvider from "./ThemeProvider";
import { SessionContext } from "@/lib/sessionContext";
import { queryClient } from "../lib/query-client";
import ReactQueryActivityIndicator from "./ui/ReactQueryActivityIndicator";

export default function Providers({
  config,
  hasSession,
  client = queryClient,
  children,
}: {
  config: AppConfig;
  hasSession: boolean;
  client?: QueryClient;
  children: ReactNode;
}) {
  return (
    <SessionContext value={hasSession}>
      <ConfigProvider initialConfig={config}>
        <ThemeProvider>
          <QueryClientProvider client={client}>
            <ReactQueryActivityIndicator />
            <ErrorNotifications />
            <UserDataBoundary>{children}</UserDataBoundary>
          </QueryClientProvider>
        </ThemeProvider>
      </ConfigProvider>
    </SessionContext>
  );
}
