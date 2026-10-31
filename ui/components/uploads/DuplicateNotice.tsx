import Link from "next/link";
import type { ImportResult } from "@/lib/activities/types";

export default function DuplicateNotice({ result }: { result: ImportResult }) {
  return (
    <div>
      <p>
        To reprocess, delete the saved activity and upload its original again.
      </p>
      <ul>
        {result.duplicates?.map((match) => (
          <li key={match.id}>
            <Link className="link" href={`/activities#activity-${match.id}`}>
              {match.title}
            </Link>
            <p>{match.reason}</p>
          </li>
        ))}
      </ul>
    </div>
  );
}
