"use client";
import Link from "next/link";
import { useAuth } from "@/lib/auth";
import AuthActions from "./auth/AuthActions";
import NavigationMenu from "./navigation/NavigationMenu";

export default function Navigation() {
  const { user } = useAuth();
  return (
    <nav className="navbar bg-base-100 shadow-sm" aria-label="Main navigation">
      <div className="flex-1">
        <div className="flex items-center gap-2">
          <Link href="/" className="btn btn-ghost text-lg">
            Move
          </Link>
          {user && (
            <div className="flex items-center gap-2">
              <Link href="/activities" className="btn btn-ghost btn-sm">
                Activities
              </Link>
              <Link href="/heatmap" className="btn btn-ghost btn-sm">
                Maps
              </Link>
              <NavigationMenu />
            </div>
          )}
        </div>
      </div>
      {!user && (
        <div className="flex-none">
          <AuthActions />
        </div>
      )}
    </nav>
  );
}
