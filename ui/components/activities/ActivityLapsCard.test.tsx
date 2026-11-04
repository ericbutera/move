import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import ActivityLapsCard from "./ActivityLapsCard";
import { lapFixture } from "@/tests/fixtures/activityAnalysis";

test("lap heading uses the saved total independently of the page", () => {
  const html = renderToStaticMarkup(
    <ActivityLapsCard laps={[lapFixture]} total={60} status="ready" />,
  );
  expect(html).toContain("60 laps");
  expect(html).toContain(lapFixture.title);
});

test.each(["pending", "unavailable", "failed"] as const)(
  "%s laps do not display an empty success or zero count",
  (status) => {
    const html = renderToStaticMarkup(
      <ActivityLapsCard laps={[]} status={status} />,
    );
    expect(html).not.toContain("0 laps");
    expect(html).not.toContain("No lap splits are available");
    expect(html).toContain(
      status === "failed" ? 'role="alert"' : 'role="status"',
    );
  },
);

test("completed empty laps remain an honest empty result", () => {
  expect(
    renderToStaticMarkup(<ActivityLapsCard laps={[]} status="empty" />),
  ).toContain("No lap splits are available");
});
