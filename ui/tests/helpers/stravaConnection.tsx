import { vi } from "vitest";
import userEvent from "@testing-library/user-event";
import { useAuth } from "@/lib/auth";
import { disconnectStrava, getStravaConnection } from "@/lib/stravaApi";
import StravaConnectionCard from "@/components/account/StravaConnectionCard";
import { authUserFactory, stravaStatusFactory } from "../fixtures";
import { authState } from "./auth";
import { renderWithClient } from "./render";

vi.mock("@/lib/auth", () => ({ useAuth: vi.fn() }));
vi.mock("@/lib/stravaApi", () => ({
  getStravaConnection: vi.fn(),
  connectStrava: vi.fn(),
  disconnectStrava: vi.fn(),
}));

export function renderStravaConnection(status = stravaStatusFactory.build()) {
  vi.mocked(useAuth).mockReturnValue(authState(authUserFactory.build()));
  vi.mocked(getStravaConnection)
    .mockReset()
    .mockResolvedValueOnce(status)
    .mockResolvedValue(stravaStatusFactory.build());
  vi.mocked(disconnectStrava).mockResolvedValue(undefined);
  return {
    ...renderWithClient(<StravaConnectionCard />),
    user: userEvent.setup(),
  };
}
