import {
  QueryClient,
  QueryClientProvider,
  type QueryClientConfig,
} from "@tanstack/react-query";
import {
  render,
  renderHook,
  type RenderOptions,
  type RenderHookOptions,
} from "@testing-library/react";
import type { ReactElement, ReactNode } from "react";

import { renderToString } from "react-dom/server";

const clients = new Set<QueryClient>();

export function createQueryClient(options: QueryClientConfig = {}) {
  const client = new QueryClient({
    ...options,
    defaultOptions: {
      ...options.defaultOptions,
      queries: {
        retry: false,
        gcTime: Infinity,
        ...options.defaultOptions?.queries,
      },
      mutations: { retry: false, ...options.defaultOptions?.mutations },
    },
  });
  clients.add(client);
  return client;
}

function queryWrapper(client: QueryClient) {
  clients.add(client);
  return function QueryWrapper({ children }: { children: ReactNode }) {
    return (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    );
  };
}

export function renderWithClient(
  ui: ReactElement,
  {
    client = createQueryClient(),
    ...options
  }: Omit<RenderOptions, "wrapper"> & { client?: QueryClient } = {},
) {
  return {
    client,
    ...render(ui, { ...options, wrapper: queryWrapper(client) }),
  };
}

export function renderHookWithClient<Result, Props>(
  hook: (props: Props) => Result,
  {
    client = createQueryClient(),
    ...options
  }: Omit<RenderHookOptions<Props>, "wrapper"> & { client?: QueryClient } = {},
) {
  return {
    client,
    ...renderHook(hook, { ...options, wrapper: queryWrapper(client) }),
  };
}

export function clearQueryClients() {
  clients.forEach((client) => client.clear());
  clients.clear();
}

export function renderServerElement(ui: ReactElement) {
  const container = document.createElement("div");
  container.innerHTML = renderToString(ui);
  document.body.append(container);
  return render(ui, { container, hydrate: true });
}
