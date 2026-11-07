"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

const links = [
  { href: "/admin/integrations", label: "Integration events" },
  { href: "/admin/integrations/strava", label: "Strava" },
];

export default function IntegrationNav() {
  const pathname = usePathname();
  return (
    <nav aria-label="Integration navigation" className="flex gap-2">
      {links.map((link) => (
        <Link
          key={link.href}
          href={link.href}
          className={`btn btn-sm ${pathname === link.href ? "btn-neutral" : "btn-ghost"}`}
          aria-current={pathname === link.href ? "page" : undefined}
        >
          {link.label}
        </Link>
      ))}
    </nav>
  );
}
