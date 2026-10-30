export const NAV_MENU_ID = "move-nav-menu";
export const TRAINING_MENU_ID = "move-nav-training-menu";
export const ACCOUNT_MENU_ID = "move-nav-account-menu";

export function closeNavPopovers() {
  for (const id of [NAV_MENU_ID, TRAINING_MENU_ID, ACCOUNT_MENU_ID]) {
    const element = document.getElementById(id);
    if (element?.matches(":popover-open")) element.hidePopover();
  }
}
