"use client";
import Link from "next/link";
import { REPORTS } from "@/lib/reports";
import { REPORTS_MENU_ID, closeNavPopovers } from "@/lib/navigation";
export default function ReportsMenu() {
  return (
    <>
      <button type="button" popoverTarget={REPORTS_MENU_ID}>
        Reports
      </button>
      <div
        id={REPORTS_MENU_ID}
        popover="auto"
        className="z-50 w-64 max-w-[calc(100vw-1rem)] p-2 shadow-lg"
      >
        <ul className="menu w-full">
          {REPORTS.map((report) => (
            <li key={report.id}>
              <Link href={`/reports/${report.id}`} onClick={closeNavPopovers}>
                {report.title}
              </Link>
            </li>
          ))}
        </ul>
      </div>
    </>
  );
}
