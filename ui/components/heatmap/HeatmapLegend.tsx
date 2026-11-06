import { useHeatmapEmphasis } from "@/lib/useHeatmapEmphasis";
import { emphasisOpacity } from "@/lib/heatmapEmphasis";
import {
  heatmapPalette,
  heatmapPaletteColor,
  type HeatmapPaletteId,
} from "@/lib/heatmapColors";
// The tile raster preserves these activity-count bands and alpha levels.
const DENSITY_STEPS = [
  { label: "1", opacity: 100 / 255 },
  { label: "2–4", opacity: 155 / 255 },
  { label: "5–9", opacity: 195 / 255 },
  { label: "10–24", opacity: 225 / 255 },
  { label: "25+", opacity: 1 },
];
export default function HeatmapLegend({ color }: { color: HeatmapPaletteId }) {
  const { value: emphasis } = useHeatmapEmphasis();
  const background = heatmapPaletteColor(heatmapPalette(color));
  return (
    <>
      <p className="text-sm opacity-70">
        Each ride counts once along a path. Adjust Route emphasis in the Color
        menu to highlight less-ridden paths, show every path equally, or
        highlight frequent routes. A white outline sits beneath the colored
        paths so crossings remain visible. Zoomed-out circles show ride counts;
        select a circle to explore its routes.
      </p>
      <div
        className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm"
        aria-label="Activities per path legend"
      >
        <span className="opacity-70">Per path</span>
        {DENSITY_STEPS.map((step) => (
          <span key={step.label} className="flex items-center gap-1.5">
            <span
              aria-hidden="true"
              className="inline-block h-[3px] w-4 rounded-full"
              style={{
                background,
                opacity: emphasisOpacity(step.opacity, emphasis),
              }}
            />
            {step.label}
          </span>
        ))}
      </div>
    </>
  );
}
