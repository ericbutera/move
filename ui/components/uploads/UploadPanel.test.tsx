import { expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import { preparedUploadPanel } from "@/tests/helpers/activityScreens";

vi.mock("@/lib/uploads/activityUpload", () => ({ uploadActivity: vi.fn() }));

it("shows the servers saved publication after an upload", async () => {
  const { user } = await preparedUploadPanel({ status: "imported" });
  await user.click(screen.getByRole("button", { name: "Upload activity" }));
  expect(await screen.findByText("Import complete.")).toBeVisible();
});

it("observes automatic publication without submitting another import", async () => {
  const { user, fetchMock } = await preparedUploadPanel({ status: "imported" });
  await user.click(screen.getByRole("button", { name: "Upload activity" }));
  await screen.findByText("Import complete.");
  expect(
    fetchMock.mock.calls.every(
      ([input]) => (input as Request).method === "GET",
    ),
  ).toBe(true);
});

it("notifies the rider when a duplicate is ignored", async () => {
  const { user } = await preparedUploadPanel({ status: "ignored" });
  await user.click(screen.getByRole("button", { name: "Upload activity" }));
  expect(
    await screen.findByText(
      "Upload ignored. An existing activity matches this file.",
    ),
  ).toBeVisible();
});
