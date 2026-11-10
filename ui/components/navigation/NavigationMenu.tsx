"use client";
import { useEffect } from "react";
import { NAV_MENU_ID, observeNavigationWidth } from "@/lib/navigation";
import AccountMenu from "./AccountMenu";
import TrainingMenu from "./TrainingMenu";
import ReportsMenu from "./ReportsMenu";

export default function NavigationMenu() {
  useEffect(observeNavigationWidth, []);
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
        popover="auto"
        className="app-navigation-menu megamenu megamenu-sm megamenu-wide max-sm:megamenu-vertical z-50 border border-base-300 bg-base-100 p-2 sm:border-0 sm:bg-transparent sm:p-0"
      >
        <span className="megamenu-active" />
        <TrainingMenu />
        <ReportsMenu />
        <AccountMenu />
      </div>
    </>
  );
}
