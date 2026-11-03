import Link from "next/link";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faUpload } from "@fortawesome/free-solid-svg-icons";
import ActivitySportFilter from "./ActivitySportFilter";

export default function ActivityListToolbar({
  sport,
  loading,
  onChange,
}: {
  sport?: string;
  loading: boolean;
  onChange: (value: string) => void;
}) {
  return (
    <div className="flex flex-wrap items-start justify-between gap-4">
      <h1 className="text-3xl font-semibold text-base-content">
        Recent activities
      </h1>
      <div className="flex items-center gap-2">
        {loading && (
          <span
            className="loading loading-spinner loading-sm"
            aria-label="Loading activities"
          />
        )}
        <ActivitySportFilter value={sport} onChange={onChange} />
        <Link
          href="/upload"
          className="btn btn-sm btn-square"
          aria-label="Upload Activity"
          title="Upload Activity"
        >
          <FontAwesomeIcon
            icon={faUpload}
            className="h-4 w-4"
            aria-hidden="true"
          />
        </Link>
      </div>
    </div>
  );
}
