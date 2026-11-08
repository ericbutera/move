import { afterEach, expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import YearFilter from "./YearFilter";
import YearFilterForm from "./YearFilterForm";
vi.mock("react", async (original) => ({
  ...(await original<typeof import("react")>()),
  useId: () => "year",
}));
afterEach(() => vi.useRealTimers());
test("year popovers show all time, five years, and apply/clear controls", () => {
  vi.useFakeTimers();
  vi.setSystemTime(new Date(2026, 10, 8));
  const html = renderToStaticMarkup(
    <YearFilter value="2024" change={vi.fn()} />,
  );
  expect(html.match(/type="radio"/g)).toHaveLength(6);
  for (const text of [
    "All time",
    "2026",
    "2025",
    "2024",
    "2023",
    "2022",
    "Apply",
    "Clear",
    'popover="auto"',
    'data-icon="filter"',
  ])
    expect(html).toContain(text);
  expect(html).toContain('checked="" value="2024"');
});
test("apply commits the draft choice and closes the popup", () => {
  const apply = vi.fn(),
    close = vi.fn(),
    preventDefault = vi.fn();
  const form = YearFilterForm({ value: "2024", select: vi.fn(), apply });
  form.props.onSubmit({
    preventDefault,
    currentTarget: { closest: () => ({ hidePopover: close }) },
  });
  expect(apply).toHaveBeenCalledWith("2024");
  expect(close).toHaveBeenCalledOnce();
  expect(preventDefault).toHaveBeenCalledOnce();
});
test("clear returns immediately to all time and closes the popup", () => {
  const apply = vi.fn(),
    select = vi.fn(),
    close = vi.fn();
  const form = YearFilterForm({ value: "2024", select, apply });
  const clear = form.props.children[1].props.children[0];
  clear.props.onClick({
    currentTarget: { closest: () => ({ hidePopover: close }) },
  });
  expect(select).toHaveBeenCalledWith("");
  expect(apply).toHaveBeenCalledWith("");
  expect(close).toHaveBeenCalledOnce();
});
