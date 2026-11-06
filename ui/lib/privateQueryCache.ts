import {
  matchQuery,
  type QueryClient,
  type QueryFilters,
} from "@tanstack/react-query";
import { CURRENT_USER_QUERY_KEY } from "./auth";

const applicationQueries: QueryFilters = {
  predicate: (query) =>
    !matchQuery({ queryKey: CURRENT_USER_QUERY_KEY }, query),
};

export async function clearPrivateQueries(
  client: QueryClient,
  signal: AbortSignal,
) {
  await client.cancelQueries(applicationQueries);
  if (signal.aborted) return false;
  client.removeQueries(applicationQueries);
  return true;
}
