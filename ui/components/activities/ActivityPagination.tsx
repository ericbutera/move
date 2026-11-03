export default function ActivityPagination({
  page,
  next,
  loading,
  onPrevious,
  onNext,
}: {
  page: number;
  next: boolean;
  loading: boolean;
  onPrevious: () => void;
  onNext: () => void;
}) {
  return (
    <nav
      className="flex items-center justify-between gap-3"
      aria-label="Activity pages"
    >
      <button
        className="btn btn-sm"
        disabled={page === 1 || loading}
        onClick={onPrevious}
      >
        Previous
      </button>
      <span className="text-sm text-base-content/60">Page {page}</span>
      <button
        className="btn btn-sm"
        disabled={!next || loading}
        onClick={onNext}
      >
        Next
      </button>
    </nav>
  );
}
