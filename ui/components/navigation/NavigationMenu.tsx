"use client";

import Link from "next/link";
import { NAV_MENU_ID } from "@/lib/navigation";
import AccountMenu from "./AccountMenu";
import TrainingMenu from "./TrainingMenu";

export default function NavigationMenu() {
  return (
    <>
      <button
        type="button"
        className="btn btn-ghost btn-sm sm:hidden"
        popoverTarget={NAV_MENU_ID}
      >
        Menu
      </button>
      <div
        id={NAV_MENU_ID}
        className="megamenu megamenu-sm megamenu-wide max-sm:megamenu-vertical z-50 border border-base-300 bg-base-100 p-2 sm:border-0 sm:bg-transparent sm:p-0"
        popover="auto"
      >
        <span className="megamenu-active" />
        <Link href="/bulk-imports">Bulk imports</Link>
        <TrainingMenu />
        <AccountMenu />
      </div>
    </>
  );
}
