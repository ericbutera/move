export default function RouteGeometryImage({
  path,
  title,
}: {
  path: string;
  title: string;
}) {
  return (
    <svg
      role="img"
      aria-label={`Route map for ${title}`}
      viewBox="0 0 1000 300"
      className="h-full w-full"
    >
      <path
        d={path}
        fill="none"
        stroke="white"
        strokeWidth="5"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <path
        d={path}
        fill="none"
        stroke="#0060df"
        strokeWidth="3"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  );
}
