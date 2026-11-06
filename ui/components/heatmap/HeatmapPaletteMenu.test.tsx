import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { HEATMAP_PALETTES } from "@/lib/heatmapColors";
import HeatmapPaletteMenu from "./HeatmapPaletteMenu";
import HeatmapColorOption from "./HeatmapColorOption";

vi.mock("@/lib/useHeatmapEmphasis", () => ({
  useHeatmapEmphasis: () => ({ value: 100, setValue: vi.fn() }),
}));

test("the palette presents every color with a uniform gradient swatch", () => {
  const html = renderToStaticMarkup(
    <HeatmapPaletteMenu value="pink" choose={vi.fn()} />,
  );
  expect(html).toContain('aria-label="Heatmap line color"');
  expect(html).toContain("grid grid-cols-2 gap-2");
  expect(html.match(/size-7 shrink-0 rounded-full/g)).toHaveLength(
    HEATMAP_PALETTES.length,
  );
  expect(html.match(/linear-gradient/g)).toHaveLength(HEATMAP_PALETTES.length);
  expect(html.match(/checked=""/g)).toHaveLength(1);
  for (const palette of HEATMAP_PALETTES) {
    expect(html).toContain(`value="${palette.id}"`);
    expect(html).toContain(palette.label);
  }
});

test("selecting a palette uses its accessible radio and chosen color", () => {
  const choose = vi.fn();
  const option = HeatmapColorOption({ id: "pink", selected: true, choose });
  const input = option.props.children[0];
  expect(input.props).toMatchObject({
    type: "radio",
    value: "pink",
    checked: true,
  });
  input.props.onChange();
  expect(choose).toHaveBeenCalledExactlyOnceWith("pink");
});
