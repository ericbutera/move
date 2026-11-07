"use client";
import Link from "next/link";
import { ACCOUNT_MENU_ID, closeNavPopovers } from "@/lib/navigation";
import { GATEWAY_LOGOUT_PATH } from "@/lib/authRoutes";
import AdminNavigationLink from "./AdminNavigationLink";
import ThemeToggle from "../ThemeToggle";

export default function AccountMenu() {
  return (
    <>
      <button type="button" popoverTarget={ACCOUNT_MENU_ID}>
        Account
      </button>
      <div
        id={ACCOUNT_MENU_ID}
        popover="auto"
        className="z-50 w-56 max-w-[calc(100vw-1rem)] p-2 shadow-lg"
      >
        <ul className="menu w-full">
          <AdminNavigationLink />
          <li>
            <Link href="/account" onClick={closeNavPopovers}>
              Account
            </Link>
          </li>
          <li>
            <ThemeToggle onChange={closeNavPopovers} />
          </li>
          <li>
            <a href={GATEWAY_LOGOUT_PATH} onClick={closeNavPopovers}>
              Sign out
            </a>
          </li>
        </ul>
      </div>
    </>
  );
}
