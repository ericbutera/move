import type { RasterLayerSpecification } from "maplibre-gl";
import { emphasisOpacity } from "./heatmapEmphasis";
import { RED_HEAT_GRADIENT, redHeatColor } from "./heatmapRedHeat";

export const HEATMAP_COLOR_STORAGE_KEY = "move-heatmap-color";

export const HEATMAP_PALETTES = [
  {
    id: "orange",
    label: "Orange",
    hue: 180,
    contrast: 0,
    brightness: 1,
    saturation: 0,
  },
  {
    id: "charcoal",
    label: "Charcoal",
    hue: 0,
    contrast: 0.6,
    brightness: 1,
    saturation: -1,
  },
  {
    id: "blue",
    label: "Blue",
    hue: 0,
    contrast: 0,
    brightness: 1,
    saturation: 0,
  },
  {
    id: "pink",
    label: "Pink",
    hue: 120,
    contrast: 0,
    brightness: 1,
    saturation: 0,
  },
  {
    id: "purple",
    label: "Purple",
    hue: 60,
    contrast: 0,
    brightness: 1,
    saturation: 0,
  },
  {
    id: "contrast",
    label: "Contrast",
    hue: 20,
    contrast: 0.5,
    brightness: 0.85,
    saturation: 0,
  },
  {
    id: "red-heat",
    label: "Red heat",
    hue: 0,
    contrast: 0,
    brightness: 1,
    saturation: 0,
  },
] as const;

export type HeatmapPaletteId = (typeof HEATMAP_PALETTES)[number]["id"];
type HeatmapPalette = (typeof HEATMAP_PALETTES)[number];

export function heatmapPalette(value?: string | null): HeatmapPalette {
  return (
    HEATMAP_PALETTES.find((palette) => palette.id === value) ??
    HEATMAP_PALETTES[2]
  );
}

export function heatmapPalettePaint(
  palette: HeatmapPalette,
): NonNullable<RasterLayerSpecification["paint"]> {
  return {
    "raster-hue-rotate": palette.hue,
    "raster-saturation": palette.saturation,
    "raster-contrast": palette.contrast,
    "raster-brightness-max": palette.brightness,
  };
}

/** Match the single-color raster shader; Red heat uses baked density colors. */
export function heatmapPaletteColor(
  palette: HeatmapPalette,
  opacity = 1,
): string {
  if (palette.id === "red-heat") return redHeatColor(opacity);
  const angle = (palette.hue * Math.PI) / 180;
  const sin = Math.sin(angle);
  const cos = Math.cos(angle);
  const weights = [
    (2 * cos + 1) / 3,
    (-Math.sqrt(3) * sin - cos + 1) / 3,
    (Math.sqrt(3) * sin - cos + 1) / 3,
  ];
  const source = [0, 96 / 255, 223 / 255];
  const contrast = 1 / (1 - palette.contrast);
  const average = source.reduce((sum, channel) => sum + channel, 0) / 3;
  const saturation =
    palette.saturation > 0
      ? 1 - 1 / (1.001 - palette.saturation)
      : -palette.saturation;
  const rgb = [0, 2, 1].map((offset) => {
    const rotated = source.reduce(
      (sum, channel, index) => sum + channel * weights[(index + offset) % 3],
      0,
    );
    const saturated = rotated + (average - rotated) * saturation;
    const adjusted = ((saturated - 0.5) * contrast + 0.5) * palette.brightness;
    return Math.round(Math.max(0, Math.min(1, adjusted)) * 255);
  });
  return `rgb(${rgb.join(", ")})`;
}

export function heatmapPaletteSwatch(palette: HeatmapPalette) {
  if (palette.id === "red-heat") return RED_HEAT_GRADIENT;
  const color = heatmapPaletteColor(palette);
  return `linear-gradient(90deg, ${color}, color-mix(in srgb, ${color} 30%, transparent))`;
}

export function heatmapDensityStyle(
  color: HeatmapPaletteId,
  base: number,
  emphasis: number,
) {
  const palette = heatmapPalette(color);
  const opacity = emphasisOpacity(base, emphasis);
  return {
    background: heatmapPaletteColor(palette, opacity),
    opacity: palette.id === "red-heat" ? 1 : opacity,
  };
}
