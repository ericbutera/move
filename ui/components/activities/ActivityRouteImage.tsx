import ActivityPreviewFrame from "./ActivityPreviewFrame";
import RouteGeometryImage from "./RouteGeometryImage";

export default function ActivityRouteImage({
  path,
  title,
  message,
}: {
  path: string;
  title: string;
  message: string;
}) {
  return (
    <ActivityPreviewFrame className="border border-base-300 text-sm text-base-content/60">
      {path ? (
        <RouteGeometryImage path={path} title={title} />
      ) : (
        <span role="status">{message}</span>
      )}
    </ActivityPreviewFrame>
  );
}
