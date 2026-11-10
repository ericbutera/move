export const NAV_MENU_ID = "move-nav-menu";
export const TRAINING_MENU_ID = "move-nav-training-menu";
export const REPORTS_MENU_ID = "move-nav-reports-menu";
export const ACCOUNT_MENU_ID = "move-nav-account-menu";

export function closeNavPopovers() {
  for (const id of [
    ACCOUNT_MENU_ID,
    TRAINING_MENU_ID,
    REPORTS_MENU_ID,
    NAV_MENU_ID,
  ]) {
    const element = document.getElementById(id);
    if (element?.matches(":popover-open")) element.hidePopover();
  }
}

// A mobile popover must leave the top layer when the desktop navigation returns.
export function observeNavigationWidth() {
  const desktop = window.matchMedia("(min-width: 40rem)");
  const closeOnDesktop = () => {
    if (desktop.matches) closeNavPopovers();
  };
  desktop.addEventListener("change", closeOnDesktop);
  return () => desktop.removeEventListener("change", closeOnDesktop);
}
