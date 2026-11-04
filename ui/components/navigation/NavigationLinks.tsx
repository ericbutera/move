"use client";
import Link from "next/link";
const links = [
  ["/activities", "Activities"],
  ["/segments", "Segments"],
  ["/fitness", "Fitness"],
  ["/leaderboards", "Leaderboards"],
  ["/achievements", "Achievements"],
  ["/heatmap", "Heatmap"],
];
export default function NavigationLinks({
  onNavigate,
}: {
  onNavigate?: () => void;
}) {
  return (
    <>
      {links.map(([href, label]) => (
        <Link
          key={href}
          href={href}
          className="btn btn-ghost btn-sm justify-start"
          onClick={onNavigate}
        >
          {label}
        </Link>
      ))}
    </>
  );
}
