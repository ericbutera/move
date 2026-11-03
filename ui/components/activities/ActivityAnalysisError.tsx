import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";

export default function ActivityAnalysisError({
  onRetry,
}: {
  onRetry: () => void;
}) {
  return (
    <AppCard as="section" aria-label="Activity details">
      <CardHeader title="Activity details" />
      <p role="alert">Activity details could not be loaded.</p>
      <button type="button" className="btn btn-sm" onClick={onRetry}>
        Try again
      </button>
    </AppCard>
  );
}
