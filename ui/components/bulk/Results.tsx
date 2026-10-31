import Link from "next/link";
import type { items } from "@/lib/bulk/api";
import Paging from "./Paging";

type Props = {
  results: Awaited<ReturnType<typeof items>>;
  page: number;
  setPage: (page: number) => void;
};
export default function Results({ results, page, setPage }: Props) {
  return (
    <section className="space-y-4" aria-label="Activity import results">
      <h2 className="text-xl font-semibold">Activity results</h2>
      <ul className="space-y-3">
        {(results.data ?? []).map((item) => (
          <li key={item.id}>
            <p>
              {item.sequence + 1}. {item.filename} · {item.status}
            </p>
            {item.error && <p>{item.error}</p>}
            {item.result?.activity_id && (
              <Link className="link" href="/activities">
                View saved activities
              </Link>
            )}
            {item.result?.duplicates?.map((match) => (
              <p key={match.id}>
                {match.title}: {match.reason}
              </p>
            ))}
          </li>
        ))}
      </ul>
      <Paging
        page={page}
        total={results.metadata.total_pages}
        setPage={setPage}
      />
    </section>
  );
}
