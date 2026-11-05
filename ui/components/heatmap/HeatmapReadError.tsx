export default function HeatmapReadError({ retry }: { retry: () => void }) {
  return (
    <p role="alert" className="heatmap-message">
      Heatmap could not be refreshed. Check your filters.{" "}
      <button className="btn btn-sm" type="button" onClick={retry}>
        Retry
      </button>
    </p>
  );
}
