type Props = { page: number; total: number; setPage: (page: number) => void };
export default function Paging({ page, total, setPage }: Props) {
  return (
    <div className="flex items-center gap-4">
      <button
        className="btn btn-sm"
        disabled={page <= 1}
        onClick={() => setPage(page - 1)}
      >
        Previous
      </button>
      <span>
        Page {page} of {Math.max(1, total)}
      </span>
      <button
        className="btn btn-sm"
        disabled={page >= total}
        onClick={() => setPage(page + 1)}
      >
        Next
      </button>
    </div>
  );
}
