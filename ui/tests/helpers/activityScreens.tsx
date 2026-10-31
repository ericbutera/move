import { uploadActivity } from "@/lib/uploads/activityUpload";
import { importCommandFactory } from "../fixtures/uploads";
import { activityFactory, activityFile } from "../fixtures/activities";
import { vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import ActivityList from "@/components/activities/ActivityList";
import UploadPanel from "@/components/uploads/UploadPanel";
import type { Activity, ImportResult } from "@/lib/activities/types";
import { authUserFactory } from "../fixtures/auth";
import { renderWithClient } from "./render";
import { mockActivityPages, mockImportRequests } from "./activities";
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

export function renderUploadPanel(outcome: Partial<ImportResult> = {}) {
  const fetchMock = mockImportRequests(outcome);
  const userID = authUserFactory.build().id;
  return {
    ...renderWithClient(<UploadPanel userID={userID} />),
    user: userEvent.setup(),
    fetchMock,
  };
}

export async function selectActivity(
  user: ReturnType<typeof userEvent.setup>,
  file: File,
) {
  await user.upload(screen.getByLabelText("Activity file"), file);
}

export async function renderActivityHistory() {
  const [first, second] = activityFactory.buildList(2);
  const setup = renderActivityList([[first], [second]]);
  await screen.findByText(first.title);
  return { ...setup, first, second };
}

export async function preparedUploadPanel(outcome: Partial<ImportResult>) {
  vi.mocked(uploadActivity).mockResolvedValue(importCommandFactory.build());
  const setup = renderUploadPanel(outcome);
  await selectActivity(setup.user, activityFile());
  return setup;
}
