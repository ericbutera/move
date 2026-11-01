import { afterEach, expect, it } from "vitest";
import { act, screen } from "@testing-library/react";
import toast from "react-hot-toast";
import { showApiErrorToast, showQueryError } from "@/lib/queryNotifications";
import { problemFactory } from "@/tests/fixtures/problems";
import {
  renderNotificationFailure,
  expectNotificationLog,
} from "@/tests/helpers/notifications";

afterEach(() => act(() => toast.remove()));

it("shows a failed action in the shared site notifications", async () => {
  const { error, problem } = renderNotificationFailure();
  expectNotificationLog(error);
  act(() => showApiErrorToast(error));
  expect(await screen.findByRole("alert")).toHaveTextContent(problem.detail!);
});

it("includes validation details with the failed action", async () => {
  const { error } = renderNotificationFailure();
  expectNotificationLog(error);
  act(() => showApiErrorToast(error));
  expect(await screen.findByRole("alert")).toHaveTextContent(
    "activity_file_id: expected UUID",
  );
});

it("explains errors without a problem description", async () => {
  const { error } = renderNotificationFailure(
    problemFactory.build({ detail: undefined, title: undefined }),
  );
  expectNotificationLog(error);
  act(() => showApiErrorToast(error));
  expect(await screen.findByRole("alert")).toHaveTextContent("Request failed");
});

it("throttles repeated failures for the same query", async () => {
  const { error } = renderNotificationFailure();
  expectNotificationLog(error);
  act(() => {
    showQueryError(error, { queryHash: "repeated-failure" });
    showQueryError(error, { queryHash: "repeated-failure" });
  });
  expect(await screen.findAllByRole("alert")).toHaveLength(1);
});

it("keeps unauthenticated queries in the sign-in flow", () => {
  const { error } = renderNotificationFailure(
    problemFactory.build({ status: 401 }),
  );
  act(() => showQueryError(error, { queryHash: "unauthenticated" }));
  expect(screen.queryByRole("alert")).not.toBeInTheDocument();
});
