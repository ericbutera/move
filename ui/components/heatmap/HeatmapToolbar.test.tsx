import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import HeatmapToolbar, { type HeatmapControls } from "./HeatmapToolbar";

vi.mock("@/lib/useHeatmapEmphasis", () => ({
  useHeatmapEmphasis: () => ({ value: 100, setValue: vi.fn() }),
}));
vi.mock("./HeatmapRebuild", () => ({
  default: () => <button>Rebuild saved maps</button>,
}));

function controls() {
  return {
    state: {
      filters: { sport: "", from: "", to: "" },
      query: { isFetching: false },
      set: vi.fn(),
      update: vi.fn(),
      refresh: vi.fn(),
    } as unknown as HeatmapControls["state"],
    palette: { color: "blue", setColor: vi.fn() },
  } satisfies HeatmapControls;
}

test("toolbar menus share one native exclusive disclosure group", () => {
  const html = renderToStaticMarkup(<HeatmapToolbar {...controls()} />);
  const menus = [...html.matchAll(/<details\b([^>]*)>/g)];
  expect(menus).toHaveLength(4);
  const groups = menus.map((menu) => /name="([^"]+)"/.exec(menu[1])?.[1]);
  expect(groups[0]).toBeTruthy();
  expect(new Set(groups).size).toBe(1);
  expect(html).toContain("Zoom preset");
  expect(html).toContain("Heatmap color: Blue");
  expect(html).toContain("Filters");
  expect(html).toContain("Heatmap help and legend");
});

test("toolbar refresh is an accessible icon that refreshes saved metadata", () => {
  const props = controls();
  const toolbar = HeatmapToolbar(props);
  const refresh = toolbar.props.children.props.children[3];
  expect(refresh.props.iconOnly).toBe(true);
  refresh.props.onRefresh();
  expect(props.state.refresh).toHaveBeenCalledOnce();
});
