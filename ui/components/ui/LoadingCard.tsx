import AppCard from "./AppCard";

export default function LoadingCard() {
  return (
    <AppCard as="section" bodyClassName="items-center py-10">
      <span
        className="loading loading-spinner loading-md"
        role="status"
        aria-label="Loading"
      />
    </AppCard>
  );
}
