import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { expectMarkup } from "@/tests/markup";
import { effortAttempt } from "@/tests/fixtures/effort";
import type { Attempt } from "@/lib/segmentDetail";
import SegmentEffortsTable from "./SegmentEffortsTable";

function renderEffort(overrides: Partial<Attempt> = {}) {
  const effort = {
    ...effortAttempt("effort"),
    rank: 1,
    award: "personal-best",
    earned_personal_rank: 1,
    ...overrides,
  };
  const html = renderToStaticMarkup(
    <SegmentEffortsTable
      efforts={[effort]}
      selection={{
        selected: [],
        toggle: vi.fn(),
        isLoading: false,
        isError: false,
      }}
    />,
  );
  const cells = Array.from(
    html.matchAll(/<td\b[^>]*>(.*?)<\/td>/gsu),
    (match) => match[1],
  );
  const headings = Array.from(
    html.matchAll(/<th\b[^>]*>(.*?)<\/th>/gsu),
    (match) => match[1],
  );
  return { cells, headings };
}

test("keeps genuine global, current personal and earned results separate", () => {
  const { cells, headings } = renderEffort({
    rank: 4,
    overall_rank: 2,
    earned_personal_rank: 1,
    earned_overall_rank: 1,
  });
  expect(headings).toHaveLength(8);
  expectMarkup(headings[3], ["Overall", "global top ten"]);
  expectMarkup(headings[4], ["Personal", "across your own saved efforts"]);
  expectMarkup(headings[5], ["Earned", "Later results do not erase it"]);
  expect(cells[0]).toBe("4");
  expectMarkup(cells[3], ["Overall #2"]);
  expect(cells[3]).not.toContain("Personal");
  expectMarkup(cells[4], ["Personal #4"]);
  expectMarkup(cells[5], ["KOM", "PR"]);
  expectMarkup(cells[6], ['href="/activities/effort"']);
});

test("does not invent a global result from a personal PR", () => {
  const { cells } = renderEffort();
  expect(cells[3]).toBe("");
  expectMarkup(cells[4], ["PR"]);
  expectMarkup(cells[5], ["PR"]);
});

test("keeps historical awards after current ranks leave both top tens", () => {
  const { cells } = renderEffort({
    rank: 11,
    overall_rank: undefined,
    earned_overall_rank: 4,
  });
  expect(cells[0]).toBe("11");
  expect(cells[3]).toBe("");
  expect(cells[4]).toBe("");
  expectMarkup(cells[5], ["Overall #4", "PR"]);
});
