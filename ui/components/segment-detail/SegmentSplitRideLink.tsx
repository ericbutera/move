import Link from "next/link";
export default function SegmentSplitRideLink({
  activityId,
}: {
  activityId?: string;
}) {
  return activityId ? (
    <Link className="btn whitespace-nowrap" href={"/activities/" + activityId}>
      View selected ride
    </Link>
  ) : (
    <button className="btn whitespace-nowrap" type="button" disabled>
      View selected ride
    </button>
  );
}
