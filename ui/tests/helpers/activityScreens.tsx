import { activityFactory } from "../fixtures/activities";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import ActivityList from "@/components/activities/ActivityList";
import type { Activity } from "@/lib/activities/types";
import { authUserFactory } from "../fixtures/auth";
import { renderWithClient } from "./render";
import { mockActivityPages } from "./activities";
import { mockPopoverDismissal } from "./browser";

export function renderActivityList(pages: Activity[][]) {
  const fetchMock = mockActivityPages(pages);
  const userID = authUserFactory.build().id;
  const rendered = renderWithClient(<ActivityList userID={userID} />);
  mockPopoverDismissal(
    rendered.getByRole("list", { name: "Activity types", hidden: true }),
  );
  return {
    ...rendered,
    user: userEvent.setup(),
    fetchMock,
  };
}

export async function renderActivityHistory() {
  const [first, second] = activityFactory.buildList(2);
  const setup = renderActivityList([[first], [second]]);
  await screen.findByText(first.title);
  return { ...setup, first, second };
}
