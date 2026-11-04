export default function HeatmapHelp() {
  return (
    <details className="text-sm">
      <summary className="cursor-pointer">About your heatmap</summary>
      <p className="mt-2 max-w-2xl">
        Each ride counts once along a path. Brighter lines show more rides.
        Indoor, virtual and non-cycling activities are excluded. Outdoor context
        may be unknown for older files. Dates select activity start times in
        UTC. Your routes remain private.
      </p>
    </details>
  );
}
