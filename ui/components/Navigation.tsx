"use client";

import Link from "next/link";
import AuthActions from "./auth/AuthActions";
import ThemeToggle from "./ThemeToggle";

export default function Navigation() {
  return (
    <nav className="navbar bg-base-100 shadow-sm" aria-label="Main navigation">
      <div className="flex-1">
        <Link href="/" className="btn btn-ghost text-lg">
          Move
        </Link>
      </div>
      <div className="flex items-center gap-3">
        <Link href="/activities" className="btn btn-ghost">
          Activities
        </Link>
        <Link href="/account" className="btn btn-ghost">
          Account
        </Link>
        <ThemeToggle />
        <AuthActions />
      </div>
    </nav>
  );
}
