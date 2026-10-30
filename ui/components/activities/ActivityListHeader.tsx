import Link from "next/link";
import { faUpload } from "@fortawesome/free-solid-svg-icons";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import type { ActivityType } from "@/lib/activities/types";
import ActivityFilter from "./ActivityFilter";

type Props = {
  type: ActivityType | "";
  fetching: boolean;
  onChange: (type: ActivityType | "") => void;
};

export default function ActivityListHeader({
  type,
  fetching,
  onChange,
}: Props) {
  return (
    <div className="flex flex-wrap items-start justify-between gap-4">
      <h2 className="text-3xl font-semibold text-base-content">
        Recent activities
      </h2>
      <div className="flex items-center gap-3">
        {fetching && (
          <span
            className="loading loading-spinner loading-sm"
            aria-label="Loading activities"
            role="status"
          />
        )}
        <div className="flex flex-wrap items-center gap-2">
          <ActivityFilter value={type} onChange={onChange} />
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
    </div>
  );
}
