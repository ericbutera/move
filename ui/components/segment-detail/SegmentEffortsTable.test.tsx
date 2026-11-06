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

test("keeps place first and labels both award columns after time", () => {
  const { cells, headings } = renderEffort();
  expect(headings).toHaveLength(7);
  expect(headings.slice(0, 3)).toEqual(["Place", "Compare", "Time"]);
  expect(headings.slice(-2)).toEqual(["Activity", "Date"]);
  expectMarkup(headings[3], [
    "Overall",
    'aria-label="Overall details"',
    'data-icon="circle-question"',
    "can change when you record more efforts",
    "tooltip-end",
  ]);
  expectMarkup(headings[4], [
    "Personal",
    'aria-label="Personal details"',
    'data-icon="circle-question"',
    "stays with the activity even if your Overall rank changes",
    "tooltip-end",
  ]);
  expect(cells).toHaveLength(7);
  expect(cells[0]).toBe("1");
  expect(cells[1]).toContain('aria-label="Add effort to comparison"');
  expect(cells[2]).not.toContain("badge");
  expectMarkup(cells[3], ["PR", "Overall is your current rank"]);
  expect(cells[3]).not.toContain("Personal is the rank earned by this effort");
  expectMarkup(cells[4], ["PR", "Personal is the rank earned by this effort"]);
  expect(cells[4]).not.toContain("Overall is your current rank");
});

test("keeps different saved current and earned positions in their own cells", () => {
  const { cells } = renderEffort({ rank: 3 });
  expect(cells[0]).toBe("3");
  expectMarkup(cells[3], ["3rd best", "Overall is your current rank"]);
  expectMarkup(cells[4], ["PR", "Personal is the rank earned by this effort"]);
});

test("keeps the place and earned PR after the current rank leaves the top ten", () => {
  const { cells } = renderEffort({ rank: 11 });
  expect(cells[0]).toBe("11");
  expect(cells[3]).toBe("");
  expectMarkup(cells[4], ["PR", "Personal is the rank earned by this effort"]);
});

test("preserves unavailable place and timing without inventing an achievement", () => {
  const { cells } = renderEffort({
    rank: null,
    award: null,
    earned_personal_rank: null,
    duration_seconds: null,
  });
  expect(cells[0]).toBe("—");
  expect(cells[2]).toContain(">--</a>");
  expect(cells[3]).toBe("");
  expect(cells[4]).toBe("");
  expect(cells[6]).toContain("Untimed");
});

test("retains the activity link and saved date in their own columns", () => {
  const { cells } = renderEffort({ started_at: "2026-10-18T14:30:00Z" });
  expectMarkup(cells[5], ['href="/activities/effort"', "effort"]);
  expect(cells[6]).toMatch(/datetime="2026-10-18T14:30:00Z"/iu);
  expect(cells[6]).toContain("October 18, 2026");
  expect(cells[6]).not.toContain("Untimed");
});
