import Link from "next/link";
import { REPORTS } from "@/lib/reports";
export default function ReportsNav({ selected }: { selected: string }) {
  return (
    <nav aria-label="Reports" className="lg:w-56 lg:shrink-0">
      <h2 className="mb-3 text-2xl font-semibold">Reports</h2>
      <ul className="menu menu-horizontal rounded-box bg-base-100 lg:menu-vertical lg:w-full">
        {REPORTS.map((report) => (
          <li key={report.id}>
            <Link
              href={`/reports/${report.id}`}
              aria-current={selected === report.id ? "page" : undefined}
              className={selected === report.id ? "menu-active" : ""}
            >
              {report.title}
            </Link>
          </li>
        ))}
      </ul>
    </nav>
  );
}
