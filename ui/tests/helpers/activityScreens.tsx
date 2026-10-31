import { uploadRecording } from "@/lib/uploads/recordingUpload";
import { fileID } from "../fixtures/uploads";
import { activityFactory, recordingFile } from "../fixtures/activities";
import { vi } from "vitest";
import { screen } from "@testing-library/react";
import DuplicateReview from "@/components/uploads/DuplicateReview";
import { importResultFactory, duplicateFactory } from "../fixtures/activities";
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

export function renderDuplicateReview() {
  const onAllow = vi.fn();
  const result = importResultFactory.build({
    status: "rejected_duplicate",
    duplicates: duplicateFactory.buildList(1),
  });
  return {
    ...renderWithClient(<DuplicateReview result={result} onAllow={onAllow} />),
    user: userEvent.setup(),
    onAllow,
  };
}

export async function selectRecording(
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
  vi.mocked(uploadRecording).mockResolvedValue(fileID);
  const setup = renderUploadPanel(outcome);
  await selectRecording(setup.user, recordingFile());
  return setup;
}
