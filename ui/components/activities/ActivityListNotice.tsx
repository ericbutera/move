import Link from "next/link";

type Props = { loading: boolean; error: boolean; empty: boolean };

export default function ActivityListNotice(props: Props) {
  if (props.loading) return <p role="status">Loading activities…</p>;
  if (props.error) return <p role="alert">Activities could not be loaded.</p>;
  if (!props.empty) return null;
  return (
    <div className="alert bg-base-100 shadow-sm">
      No activities found.{" "}
      <Link className="link" href="/upload">
        Upload an activity
      </Link>
    </div>
  );
}
