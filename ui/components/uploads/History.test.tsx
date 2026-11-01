import { expect, it } from "vitest";
import { screen } from "@testing-library/react";
import { renderUploadHistory } from "@/tests/helpers/uploadHistory";
import { uploadHistoryFactory } from "@/tests/fixtures/uploadHistory";

it("shows retained uploads from saved history", async () => {
  const upload = uploadHistoryFactory.build();
  renderUploadHistory([[upload]]);
  expect(await screen.findByText(upload.filename)).toBeVisible();
});

it("opens the next page of saved uploads", async () => {
  const first = uploadHistoryFactory.build({ filename: "first.gpx" });
  const second = uploadHistoryFactory.build({ filename: "second.gpx" });
  const { user } = renderUploadHistory([[first], [second]]);
  await screen.findByText(first.filename);
  await user.click(screen.getByRole("button", { name: "Next" }));
  expect(await screen.findByText(second.filename)).toBeVisible();
});
