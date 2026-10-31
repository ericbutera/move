import type { ImportCommand } from "@/lib/activities/types";
import { expect, it, vi } from "vitest";
import { act } from "@testing-library/react";
import { uploadActivity } from "./activityUpload";
import { activityFile } from "@/tests/fixtures/activities";
import { importCommandFactory } from "@/tests/fixtures/uploads";
import { renderActivityUpload } from "@/tests/helpers/activityHooks";
import { deferred } from "@/tests/helpers/async";

vi.mock("./activityUpload", () => ({ uploadActivity: vi.fn() }));

it("ignores a completed upload after its owner screen unmounts", async () => {
  const pending = deferred<ImportCommand>();
  vi.mocked(uploadActivity).mockReturnValue(pending.promise);
  const { result, onUploaded, unmount } = renderActivityUpload();
  await act(async () => result.current.mutate(activityFile()));
  unmount();
  await act(async () => pending.resolve(importCommandFactory.build()));
  expect(onUploaded).not.toHaveBeenCalled();
});
