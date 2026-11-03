import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import UploadHistoryNotice from "./UploadHistoryNotice";
import UploadHistoryTable from "./UploadHistoryTable";

test("uploaded-file history links completed activities and shows failures", () => {
  const receipt = {
    id: "upload",
    filename: "ride.fit",
    size_bytes: 100,
    created_at: "2026-11-02T12:00:00Z",
    activity_id: "ride",
    message: null,
    status: "completed" as const,
  };
  const html = renderToStaticMarkup(
    <UploadHistoryTable
      uploads={[
        receipt,
        {
          ...receipt,
          id: "failed",
          status: "failed",
          activity_id: null,
          message: "Unreadable recording",
        },
      ]}
    />,
  );
  for (const text of [
    "ride.fit",
    "completed",
    "/activities/ride",
    "Unreadable recording",
  ])
    expect(html).toContain(text);
});

test("upload history error and loading states take precedence over empty results", () => {
  const failed = renderToStaticMarkup(
    <UploadHistoryNotice
      loading={false}
      error={true}
      empty={true}
      onRetry={() => undefined}
    />,
  );
  expect(failed).toContain("Try again");
  expect(failed).not.toContain("No uploads yet");
  const loading = renderToStaticMarkup(
    <UploadHistoryNotice
      loading={true}
      error={false}
      empty={true}
      onRetry={() => undefined}
    />,
  );
  expect(loading).toContain("Loading uploaded files");
});
