import { beforeEach, expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { lapFixture } from "@/tests/fixtures/activityAnalysis";
import ActivityLapDetailsButton from "./ActivityLapDetailsButton";
import ActivityLapDetailsModal from "./ActivityLapDetailsModal";
const state = vi.hoisted(() => ({ open: false, setOpen: vi.fn() }));
vi.mock("react", async () => ({
  ...(await vi.importActual("react")),
  useState: () => [state.open, state.setOpen],
}));
beforeEach(() => {
  state.open = false;
  vi.clearAllMocks();
});
test("lap details stay closed until requested and close through the modal callback", () => {
  const closed = ActivityLapDetailsButton({ lap: lapFixture });
  const html = renderToStaticMarkup(closed);
  expect(html).toContain('aria-haspopup="dialog"');
  expect(html).toContain("Details for lap 1: Warm up");
  expect(html).not.toContain("<dialog");
  closed.props.children[0].props.onClick();
  expect(state.setOpen).toHaveBeenCalledWith(true);
  state.open = true;
  const opened = ActivityLapDetailsButton({ lap: lapFixture });
  const dialog = opened.props.children[1];
  expect(renderToStaticMarkup(opened)).toContain("Lap 1: Warm up");
  if (!dialog) throw new Error("Lap details dialog did not open");
  dialog.props.onClose();
  expect(state.setOpen).toHaveBeenLastCalledWith(false);
});
test("lap modal shows only the requested lap's saved measurements and provides Close", () => {
  const onClose = vi.fn();
  const modal = ActivityLapDetailsModal({
    lap: { ...lapFixture, lap_index: 2, title: "Descent" },
    onClose,
  });
  const html = renderToStaticMarkup(modal);
  expect(html).toContain("Lap 3: Descent");
  expect(html).toContain("80 rpm");
  expect(html).toContain("0 W");
  expect(html).toContain("Moving time");
  expect(html).not.toContain("Warm up");
  modal.props.children[1].props.children.props.onClick();
  expect(onClose).toHaveBeenCalledOnce();
});
