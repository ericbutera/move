"use client";
import { useMemo } from "react";
import { useQuery } from "@tanstack/react-query";
import createClient from "openapi-fetch";
import { fetchWithRequestContext } from "./api";
import { useConfig } from "./config-context";
import type { paths } from "./openapi";
import type { TransferEntry, TransferUser } from "./segmentTransfer";
type Client = ReturnType<typeof createClient<paths>>;

async function users(
  client: Client,
  signal: AbortSignal,
): Promise<TransferUser[]> {
  const result: TransferUser[] = [];
  for (let page = 1; ; page++) {
    const { data } = await client.GET("/admin/users", {
      params: { query: { page, per_page: 100 } },
      signal,
    });
    if (!data) throw new Error("Could not load users.");
    result.push(
      ...(data.users ?? []).map((user) => ({
        id: user.id,
        label: user.name + " (" + user.email + ")",
      })),
    );
    if (page >= data.total_pages) return result;
  }
}
async function load(client: Client, id: string) {
  const entries: TransferEntry[] = [];
  let after: string | undefined;
  do {
    const { data } = await client.GET("/admin/users/{id}/segments/export", {
      params: { path: { id }, query: { after } },
    });
    if (!data) throw new Error("Could not export segments.");
    entries.push(...(data.segments ?? []));
    after = data.next_cursor;
  } while (after);
  return entries;
}
async function save(client: Client, id: string, entry: TransferEntry) {
  const { data } = await client.POST("/admin/users/{id}/segments/import", {
    params: { path: { id } },
    body: entry,
  });
  if (!data) throw new Error("Could not import segment.");
  return data.status;
}
export function useSegmentTransfer() {
  const { API_URL } = useConfig();
  const client = useMemo(
    () =>
      createClient<paths>({ baseUrl: API_URL, fetch: fetchWithRequestContext }),
    [API_URL],
  );
  const userQuery = useQuery({
    queryKey: ["segment-transfer-users", API_URL],
    queryFn: ({ signal }) => users(client, signal),
  });
  return {
    users: userQuery,
    load: (id: string) => load(client, id),
    save: (id: string, entry: TransferEntry) => save(client, id, entry),
  };
}
