import { beforeEach, expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { useAuth } from "./auth";
import { SessionContext } from "./sessionContext";

const query = vi.hoisted(() => vi.fn());
vi.mock("./useApi", () => ({ useApi: () => ({ useQuery: query }) }));

function AuthProbe() {
  const { user } = useAuth();
  return <span>{user?.id ?? "signed out"}</span>;
}

function renderSession(hasSession: boolean) {
  return renderToStaticMarkup(
    <SessionContext value={hasSession}>
      <AuthProbe />
    </SessionContext>,
  );
}

beforeEach(() => {
  query.mockReset();
  query.mockReturnValue({
    data: { id: "cached-owner" },
    isError: false,
    isLoading: false,
  });
});

test("signed-out pages neither request identity nor expose a cached private profile", () => {
  expect(renderSession(false)).toContain("signed out");
  expect(query.mock.calls[0][3]).toMatchObject({ enabled: false });
});

test("a forwarded session uses the generated identity query", () => {
  expect(renderSession(true)).toContain("cached-owner");
  expect(query.mock.calls[0].slice(0, 2)).toEqual(["post", "/auth/identity"]);
  expect(query.mock.calls[0][3]).toMatchObject({ enabled: true, retry: false });
});

test("API verification failure keeps a forwarded session signed out", () => {
  query.mockReturnValue({
    data: { id: "cached-owner" },
    isError: true,
    isLoading: false,
  });
  expect(renderSession(true)).toContain("signed out");
});
