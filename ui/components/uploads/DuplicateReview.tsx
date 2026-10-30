import type { ImportResult } from "@/lib/activities/types";
import ActivityRow from "../activities/ActivityRow";

export default function DuplicateReview({
  result,
  onAllow,
}: {
  result: ImportResult;
  onAllow: () => void;
}) {
  return (
    <div>
      <p>This recording may already be in your history.</p>
      <ul>
        {result.duplicates?.map((match) => (
          <li key={match.id}>
            <ul>
              <ActivityRow activity={match} />
            </ul>
            <p>{match.reason}</p>
          </li>
        ))}
      </ul>
      <button type="button" className="btn btn-outline mt-3" onClick={onAllow}>
        Import as a separate activity anyway
      </button>
    </div>
  );
}
