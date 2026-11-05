import type { MapOverlay } from "@/lib/activityMapOverlays";
type Props = {
  overlay: MapOverlay;
  color: string;
  selected: boolean;
  showCount: boolean;
  toggle: () => void;
  hover: (id: string | null) => void;
};
export default function ActivityMapLegendItem({
  overlay,
  color,
  selected,
  showCount,
  toggle,
  hover,
}: Props) {
  return (
    <button
      type="button"
      className={
        "btn btn-sm max-w-full border-base-300 " +
        (selected ? "bg-base-200" : "bg-base-100")
      }
      aria-label={"Highlight " + overlay.title}
      aria-pressed={selected}
      onClick={toggle}
      onMouseEnter={() => hover(overlay.id)}
      onMouseLeave={() => hover(null)}
      onFocus={() => hover(overlay.id)}
      onBlur={() => hover(null)}
    >
      <span
        aria-hidden="true"
        className="status status-lg shrink-0 rounded-full bg-none shadow-none"
        style={{ backgroundColor: color }}
      />
      <span className="min-w-0 truncate">{overlay.title}</span>
      {showCount && (
        <span className="badge badge-ghost badge-sm">
          {overlay.effort_count}
        </span>
      )}
    </button>
  );
}
