"use client";
import Link from "next/link";
import AuthActions from "../auth/AuthActions";
import ThemeToggle from "../ThemeToggle";
export default function AccountMenu({
  onNavigate,
}: {
  onNavigate?: () => void;
}) {
  return (
    <ul className="menu w-full">
      <li>
        <Link href="/account" onClick={onNavigate}>
          Account
        </Link>
      </li>
      <li>
        <ThemeToggle />
      </li>
      <li>
        <AuthActions />
      </li>
    </ul>
  );
}
