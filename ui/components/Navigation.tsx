"use client";

import Link from "next/link";
import NavigationMenu from "./navigation/NavigationMenu";

export default function Navigation() {
  return (
    <nav className="navbar bg-base-100 shadow-sm" aria-label="Main navigation">
      <div className="flex-1">
        <div className="flex items-center gap-2">
          <Link href="/" className="btn btn-ghost normal-case text-lg">
            Move
          </Link>
          <Link href="/" className="btn btn-ghost btn-sm">
            Home
          </Link>
          <Link href="/activities" className="btn btn-ghost btn-sm">
            Activities
          </Link>
          <Link href="/uploads" className="btn btn-ghost btn-sm">
            Uploads
          </Link>
          <button type="button" className="btn btn-ghost btn-sm" disabled>
            Maps
          </button>
          <NavigationMenu />
        </div>
      </div>
    </nav>
  );
}
