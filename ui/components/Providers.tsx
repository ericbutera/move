"use client";

import { QueryClientProvider, type QueryClient } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { Toaster } from "react-hot-toast";
import type { AppConfig } from "../lib/config";
import { ConfigProvider } from "../lib/config-context";
import UserDataBoundary from "./UserDataBoundary";
import ThemeProvider from "./ThemeProvider";
import { queryClient } from "../lib/query-client";
import ReactQueryActivityIndicator from "./ui/ReactQueryActivityIndicator";

export default function Providers({
  config,
  client = queryClient,
  children,
}: {
  config: AppConfig;
  client?: QueryClient;
  children: ReactNode;
}) {
  return (
    <ConfigProvider initialConfig={config}>
      <ThemeProvider>
        <QueryClientProvider client={client}>
          <ReactQueryActivityIndicator />
          <UserDataBoundary>
            {children}
            <Toaster position="top-right" />
          </UserDataBoundary>
        </QueryClientProvider>
      </ThemeProvider>
    </ConfigProvider>
  );
}
