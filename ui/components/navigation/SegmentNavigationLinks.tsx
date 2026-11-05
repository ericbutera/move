"use client";
import Link from "next/link";
import { SEGMENT_REPORTS } from "@/lib/segmentReports";
import { closeNavPopovers } from "@/lib/navigation";
export default function SegmentNavigationLinks() {
  return (
    <ul>
      <li className="menu-title">Segments</li>
      <li>
        <Link href="/segments" onClick={closeNavPopovers}>
          Segments
        </Link>
      </li>
      {Object.values(SEGMENT_REPORTS).map((report) => (
        <li key={report.path}>
          <Link href={report.path} onClick={closeNavPopovers}>
            {report.title}
          </Link>
        </li>
      ))}
    </ul>
  );
}
