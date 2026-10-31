type Props = { page: number; total: number; onPage: (page: number) => void };

export default function PageControls({ page, total, onPage }: Props) {
  return (
    <div className="flex gap-3 mt-4">
      <button
        className="btn"
        disabled={page === 1}
        onClick={() => onPage(page - 1)}
      >
        Previous
      </button>
      <span>Page {page}</span>
      <button
        className="btn"
        disabled={page >= total}
        onClick={() => onPage(page + 1)}
      >
        Next
      </button>
    </div>
  );
}
