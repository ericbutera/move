"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

const links = [
  ["/admin/segments", "Segments"],
  ["/admin/users", "Users"],
  ["/admin/feature-flags", "Feature Flags"],
  ["/admin/integrations", "Integrations"],
  ["/admin/activities", "Activities"],
  ["/admin/workflows", "Workflow runs"],
];

export default function AdminNav() {
  const pathname = usePathname();
  return (
    <nav aria-label="Admin navigation" className="mt-4 flex flex-wrap gap-2">
      {links.map(([href, label]) => {
        const active = pathname.startsWith(href);
        return (
          <Link
            key={href}
            href={href}
            aria-current={active ? "page" : undefined}
            className={`btn btn-sm ${active ? "btn-neutral" : "btn-ghost"}`}
          >
            {label}
          </Link>
        );
      })}
    </nav>
  );
}
