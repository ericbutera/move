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
    <div className="grid h-[300px] w-full place-items-center overflow-hidden rounded-box border border-base-300 bg-base-200 text-sm text-base-content/60">
      {path ? (
        <RouteGeometryImage path={path} title={title} />
      ) : (
        <span role="status">{message}</span>
      )}
    </div>
  );
}
