import { beforeEach, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useAuth } from "@/lib/auth";
import { disconnectStrava, getStravaConnection } from "@/lib/stravaApi";
import { authUserFactory, stravaStatusFactory } from "@/tests/fixtures";
import { authState } from "@/tests/helpers/auth";
import { renderWithClient } from "@/tests/helpers/render";
import StravaConnectionCard from "./StravaConnectionCard";

vi.mock("@/lib/auth", () => ({ useAuth: vi.fn() }));
vi.mock("@/lib/stravaApi", () => ({
  getStravaConnection: vi.fn(),
  connectStrava: vi.fn(),
  disconnectStrava: vi.fn(),
}));

beforeEach(() => {
  vi.resetAllMocks();
  vi.mocked(useAuth).mockReturnValue(authState(authUserFactory.build()));
});

it("shows disconnect only for a connected athlete and returns to connect after disconnect", async () => {
  vi.mocked(getStravaConnection)
    .mockResolvedValueOnce(
      stravaStatusFactory.build({ connection: { athlete_id: "123" } }),
    )
    .mockResolvedValue(stravaStatusFactory.build());
  vi.mocked(disconnectStrava).mockResolvedValue(undefined);
  const user = userEvent.setup();
  renderWithClient(<StravaConnectionCard />);

  await user.click(
    await screen.findByRole("button", { name: "Disconnect Strava" }),
  );

  expect(
    await screen.findByRole("button", { name: "Connect Strava" }),
  ).toBeEnabled();
  expect(
    screen.queryByRole("button", { name: "Disconnect Strava" }),
  ).not.toBeInTheDocument();
});

it("hides disconnect when there is no connected athlete", async () => {
  vi.mocked(getStravaConnection).mockResolvedValue(stravaStatusFactory.build());
  renderWithClient(<StravaConnectionCard />);

  expect(
    await screen.findByRole("button", { name: "Connect Strava" }),
  ).toBeEnabled();
  expect(
    screen.queryByRole("button", { name: "Disconnect Strava" }),
  ).not.toBeInTheDocument();
});

it("offers cleanup retry instead of reconnect when remote unlink fails", async () => {
  vi.mocked(getStravaConnection)
    .mockResolvedValueOnce(
      stravaStatusFactory.build({ connection: { athlete_id: "123" } }),
    )
    .mockResolvedValueOnce(stravaStatusFactory.build({ disconnecting: true }))
    .mockResolvedValue(stravaStatusFactory.build());
  vi.mocked(disconnectStrava)
    .mockRejectedValueOnce(new Error("Gateway cleanup failed."))
    .mockResolvedValue(undefined);
  const user = userEvent.setup();
  renderWithClient(<StravaConnectionCard />);
  await user.click(
    await screen.findByRole("button", { name: "Disconnect Strava" }),
  );

  expect(await screen.findByText("Gateway cleanup failed.")).toBeVisible();
  expect(
    screen.queryByRole("button", { name: "Connect Strava" }),
  ).not.toBeInTheDocument();
  expect(
    screen.queryByRole("button", { name: "Disconnect Strava" }),
  ).not.toBeInTheDocument();
  await user.click(
    await screen.findByRole("button", { name: "Retry Strava cleanup" }),
  );

  expect(
    await screen.findByRole("button", { name: "Connect Strava" }),
  ).toBeEnabled();
});
