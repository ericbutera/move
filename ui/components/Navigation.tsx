"use client";
import Link from "next/link";
import NavigationMenu from "./navigation/NavigationMenu";
import NavigationLinks from "./navigation/NavigationLinks";
export default function Navigation() {
  return (
    <nav className="navbar bg-base-100 shadow-sm" aria-label="Main navigation">
      <div className="flex min-w-0 flex-1 items-center gap-2">
        <Link href="/" className="btn btn-ghost text-lg">
          Move
        </Link>
        <Link href="/upload" className="btn btn-primary btn-sm">
          Add activity
        </Link>
        <div className="hidden items-center gap-1 lg:flex">
          <NavigationLinks />
        </div>
        <NavigationMenu />
      </div>
    </nav>
  );
}
