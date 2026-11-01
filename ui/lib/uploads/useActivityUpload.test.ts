import { expect, it } from "vitest";
import { act, waitFor } from "@testing-library/react";
import { activityFile } from "@/tests/fixtures/activities";
import { importCommandFactory } from "@/tests/fixtures/uploads";
import { renderActivityUpload } from "@/tests/helpers/activityHooks";
import { deferred } from "@/tests/helpers/async";
import { mockJsonFetch } from "@/tests/helpers/http";

it("opens the accepted import after an activity upload", async () => {
  const command = importCommandFactory.build();
  mockJsonFetch(command);
  const { result, onUploaded } = renderActivityUpload();
  act(() => result.current.mutate(activityFile()));
  await waitFor(() => expect(onUploaded).toHaveBeenCalledWith(command));
});

it("ignores a completed upload after its owner screen unmounts", async () => {
  const pending = deferred<Response>();
  mockJsonFetch(null).mockReturnValue(pending.promise);
  const { result, onUploaded, unmount } = renderActivityUpload();
  await act(async () => result.current.mutate(activityFile()));
  unmount();
  await act(async () =>
    pending.resolve(Response.json(importCommandFactory.build())),
  );
  expect(onUploaded).not.toHaveBeenCalled();
});
