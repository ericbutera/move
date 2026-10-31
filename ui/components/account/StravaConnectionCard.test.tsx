import { expect, it } from "vitest";
import { screen } from "@testing-library/react";
import { stravaStatusFactory } from "@/tests/fixtures";
import { renderStravaConnection } from "@/tests/helpers/stravaConnection";

it("offers a new connection after disconnecting the linked athlete", async () => {
  const { user } = renderStravaConnection(
    stravaStatusFactory.build({ connection: { athlete_id: "123" } }),
  );
  await user.click(
    await screen.findByRole("button", { name: "Disconnect Strava" }),
  );
  expect(
    await screen.findByRole("button", { name: "Connect Strava" }),
  ).toBeEnabled();
});

it("offers a connection for an unlinked account", async () => {
  renderStravaConnection();
  expect(
    await screen.findByRole("button", { name: "Connect Strava" }),
  ).toBeEnabled();
});
