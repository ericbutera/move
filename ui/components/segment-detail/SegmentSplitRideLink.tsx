import Link from "next/link";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faEye } from "@fortawesome/free-solid-svg-icons";
export default function SegmentSplitRideLink({
  activityId,
}: {
  activityId?: string;
}) {
  const attributes = {
    className: "btn btn-square btn-ghost",
    "aria-label": "View selected ride",
    title: "View selected ride",
  };
  const icon = <FontAwesomeIcon icon={faEye} aria-hidden="true" />;
  return activityId ? (
    <Link {...attributes} href={"/activities/" + activityId}>
      {icon}
    </Link>
  ) : (
    <button {...attributes} type="button" disabled>
      {icon}
    </button>
  );
}
