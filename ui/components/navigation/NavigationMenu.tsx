"use client";
import { useRef } from "react";
import AccountMenu from "./AccountMenu";
import NavigationLinks from "./NavigationLinks";
export default function NavigationMenu() {
  const menu = useRef<HTMLDetailsElement>(null);
  function close() {
    menu.current?.removeAttribute("open");
  }
  return (
    <details ref={menu} className="dropdown dropdown-end ml-auto">
      <summary className="btn btn-ghost btn-sm">Menu</summary>
      <div className="dropdown-content z-50 mt-2 w-64 max-w-[calc(100vw-2rem)] rounded-box border border-base-300 bg-base-100 p-2 shadow-xl">
        <div className="grid gap-1 lg:hidden">
          <NavigationLinks onNavigate={close} />
        </div>
        <AccountMenu onNavigate={close} />
      </div>
    </details>
  );
}
