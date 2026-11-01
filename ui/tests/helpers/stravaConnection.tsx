import { vi } from "vitest";
import userEvent from "@testing-library/user-event";
import StravaConnectionCard from "@/components/account/StravaConnectionCard";
import { stravaStatusFactory } from "../fixtures";
import { renderWithClient } from "./render";

export function renderStravaConnection(status = stravaStatusFactory.build()) {
  let currentStatus = status;
  vi.stubGlobal(
    "fetch",
    vi.fn<typeof fetch>().mockImplementation(async (input) => {
      if ((input as Request).method === "DELETE") {
        currentStatus = stravaStatusFactory.build();
        return new Response(null, { status: 204 });
      }
      return Response.json(currentStatus);
    }),
  );
  return {
    ...renderWithClient(<StravaConnectionCard />),
    user: userEvent.setup(),
  };
}
