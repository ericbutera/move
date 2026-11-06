import { QueryClient } from "@tanstack/react-query";
import { expect, test } from "vitest";
import { CURRENT_USER_QUERY_KEY } from "./auth";
import { clearPrivateQueries } from "./privateQueryCache";

const activityKey = ["get", "/activities"];

test("identity transitions remove application data while retaining the identity query", async () => {
  const client = new QueryClient();
  client.setQueryData(CURRENT_USER_QUERY_KEY, { pid: "new-user" });
  client.setQueryData(activityKey, { title: "previous user's private ride" });
  client.setQueryData(["get", "/maps/heatmap"], { count: 42 });
  expect(await clearPrivateQueries(client, new AbortController().signal)).toBe(
    true,
  );
  expect(client.getQueryData(activityKey)).toBeUndefined();
  expect(client.getQueryData(["get", "/maps/heatmap"])).toBeUndefined();
  expect(client.getQueryData(CURRENT_USER_QUERY_KEY)).toEqual({
    pid: "new-user",
  });
  client.clear();
});

test("an old tenant's in-flight request cannot repopulate the cache after cancellation", async () => {
  const client = new QueryClient();
  let finish: (value: string) => void = () => {};
  const deferred = new Promise<string>((resolve) => {
    finish = resolve;
  });
  const pending = client
    .fetchQuery({ queryKey: activityKey, queryFn: () => deferred })
    .catch(() => null);
  await clearPrivateQueries(client, new AbortController().signal);
  finish("previous user's private ride");
  await pending;
  expect(client.getQueryData(activityKey)).toBeUndefined();
  client.clear();
});

test("a superseded identity transition cannot remove the next tenant's data", async () => {
  const client = new QueryClient();
  const controller = new AbortController();
  const pending = clearPrivateQueries(client, controller.signal);
  controller.abort();
  client.setQueryData(activityKey, { title: "new user's ride" });
  expect(await pending).toBe(false);
  expect(client.getQueryData(activityKey)).toEqual({
    title: "new user's ride",
  });
  client.clear();
});
