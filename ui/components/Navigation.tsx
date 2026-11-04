"use client";

import Link from "next/link";
import NavigationMenu from "./navigation/NavigationMenu";

export default function Navigation() {
  return (
    <nav className="navbar bg-base-100 shadow-sm" aria-label="Main navigation">
      <div className="flex flex-1 items-center gap-2">
        <Link href="/" className="btn btn-ghost text-lg">
          Move
        </Link>
        <Link href="/upload" className="btn btn-primary btn-sm">
          Add activity
        </Link>
        <Link href="/activities" className="btn btn-ghost btn-sm">
          Activities
        </Link>
        <Link href="/segments" className="btn btn-ghost btn-sm">
          Segments
        </Link>
        <Link href="/fitness" className="btn btn-ghost btn-sm">
          Fitness
        </Link>
        <NavigationMenu />
      </div>
    </nav>
  );
}
