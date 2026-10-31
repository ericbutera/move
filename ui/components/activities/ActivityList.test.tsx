import { expect, it } from "vitest";
import { screen, waitFor } from "@testing-library/react";
import { activityFactory } from "@/tests/fixtures/activities";
import {
  renderActivityList,
  renderActivityHistory,
} from "@/tests/helpers/activityScreens";
import { requestQuery } from "@/tests/helpers/http";

it("shows the saved activity title", async () => {
  const activity = activityFactory.build();
  renderActivityList([[activity]]);
  expect(await screen.findByText(activity.title)).toBeVisible();
});

it("explains an activity without a saved location", async () => {
  renderActivityList([[activityFactory.build({ location: "" })]]);
  expect(await screen.findByText("Location unavailable")).toBeVisible();
});

it("adds the next saved page to activity history", async () => {
  const { user, second } = await renderActivityHistory();
  await user.click(screen.getByRole("button", { name: "Load more" }));
  expect(await screen.findByText(second.title)).toBeVisible();
});

it("stops offering another page at the end of history", async () => {
  const { user, second } = await renderActivityHistory();
  await user.click(screen.getByRole("button", { name: "Load more" }));
  await screen.findByText(second.title);
  expect(
    screen.queryByRole("button", { name: "Load more" }),
  ).not.toBeInTheDocument();
});

it("starts a sport filter without the previous page cursor", async () => {
  const { user, second, fetchMock } = await renderActivityHistory();
  await user.click(screen.getByRole("button", { name: "Load more" }));
  await screen.findByText(second.title);
  await user.click(
    screen.getByRole("button", { name: "Activity type: All activity types" }),
  );
  await user.click(screen.getByRole("button", { name: "Running" }));
  await waitFor(() =>
    expect({
      activityType: requestQuery(fetchMock, -1).get("activity_type"),
      cursor: requestQuery(fetchMock, -1).get("cursor"),
    }).toEqual({ activityType: "run", cursor: null }),
  );
});

it("explains empty activity history", async () => {
  renderActivityList([[]]);
  expect(await screen.findByText(/No activities yet/)).toBeVisible();
});
