import { expect, it } from "vitest";
import { screen, waitFor } from "@testing-library/react";
import { activityFactory } from "@/tests/fixtures/activities";
import { renderActivityList } from "@/tests/helpers/activityScreens";
import { requestQuery } from "@/tests/helpers/http";

it("shows saved metadata and explains a missing location", async () => {
  const activity = activityFactory.build({ location: "" });

  renderActivityList([[activity]]);

  expect(await screen.findByText(activity.title)).toBeVisible();
  expect(screen.getByText("Location unavailable")).toBeVisible();
});

it("loads the next page and stops at the end of history", async () => {
  const [first, second] = activityFactory.buildList(2);
  const { user, fetchMock } = renderActivityList([[first], [second]]);
  await screen.findByText(first.title);

  await user.click(screen.getByRole("button", { name: "Load more" }));

  expect(await screen.findByText(second.title)).toBeVisible();
  expect(requestQuery(fetchMock, 1).get("cursor")).toBe("page-1");
  expect(
    screen.queryByRole("button", { name: "Load more" }),
  ).not.toBeInTheDocument();
});

it("starts fresh history when the sport changes", async () => {
  const [first, second] = activityFactory.buildList(2);
  const { user, fetchMock } = renderActivityList([[first], [second]]);
  await screen.findByText(first.title);
  await user.click(screen.getByRole("button", { name: "Load more" }));
  await screen.findByText(second.title);

  await user.click(
    screen.getByRole("button", { name: "Activity type: All activity types" }),
  );
  await user.click(screen.getByRole("button", { name: "Running" }));

  await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(3));
  expect(requestQuery(fetchMock, -1).get("activity_type")).toBe("run");
  expect(requestQuery(fetchMock, -1).has("cursor")).toBe(false);
});

it("explains empty history", async () => {
  renderActivityList([[]]);

  expect(await screen.findByText(/No activities yet/)).toBeVisible();
});
