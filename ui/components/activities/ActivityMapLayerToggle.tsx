import type { OverlayKind } from "@/lib/activityMapSelection";
export default function ActivityMapLayerToggle({
  kind,
  checked,
  change,
}: {
  kind: OverlayKind;
  checked: boolean;
  change: (value: boolean) => void;
}) {
  return (
    <label className="flex items-center gap-2 text-sm">
      <input
        type="checkbox"
        className="checkbox checkbox-sm"
        checked={checked}
        onChange={(event) => change(event.target.checked)}
      />
      {kind === "segments" ? "Segments" : "Climbs"}
    </label>
  );
}
