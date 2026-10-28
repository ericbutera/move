import { act, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { CURRENT_USER_QUERY_KEY, useAuth } from "../../lib/auth";
import { authProfileFactory, privateCacheEntry } from "../../tests/fixtures";
import { renderWithProviders } from "../../tests/helpers/providers";
import { mockJsonFetch } from "../../tests/helpers/http";

function Identity() {
  const { user } = useAuth();
  return <p>{user?.email}</p>;
}

it("clears the previous owner's private cache when identity changes", async () => {
  const [first, second] = authProfileFactory.buildList(2);
  const fetch = mockJsonFetch(first);
  const { client } = renderWithProviders(<Identity />);
  await screen.findByText(first.email);
  client.setQueryData(privateCacheEntry.key, privateCacheEntry.value);
  fetch.mockImplementation(async () => Response.json(second));
  await act(async () => {
    await client.invalidateQueries({ queryKey: CURRENT_USER_QUERY_KEY });
  });
  await screen.findByText(second.email);
  expect(client.getQueryData(privateCacheEntry.key)).toBeUndefined();
});
