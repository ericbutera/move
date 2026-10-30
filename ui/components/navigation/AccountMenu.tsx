"use client";

import Link from "next/link";
import { ACCOUNT_MENU_ID, closeNavPopovers } from "@/lib/navigation";
import AuthActions from "../auth/AuthActions";
import ThemeToggle from "../ThemeToggle";

export default function AccountMenu() {
  return (
    <>
      <button type="button" popoverTarget={ACCOUNT_MENU_ID}>
        Account
      </button>
      <div
        id={ACCOUNT_MENU_ID}
        className="z-50 w-56 max-w-[calc(100vw-1rem)] p-2 shadow-lg"
        popover="auto"
      >
        <ul className="menu w-full">
          <li>
            <Link href="/account" onClick={closeNavPopovers}>
              Account
            </Link>
          </li>
          <li>
            <button type="button" disabled>
              Admin
            </button>
          </li>
          <li onClick={closeNavPopovers}>
            <ThemeToggle />
          </li>
          <li onClick={closeNavPopovers}>
            <AuthActions />
          </li>
        </ul>
      </div>
    </>
  );
}
