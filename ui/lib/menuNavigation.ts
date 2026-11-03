import type { KeyboardEvent } from "react";

export function navigateMenu(event: KeyboardEvent<HTMLElement>) {
  const menu = event.currentTarget;
  if (event.key === "Tab") {
    menu.hidePopover();
    return;
  }
  const buttons = Array.from(
    menu.querySelectorAll<HTMLButtonElement>("button"),
  );
  const current = buttons.indexOf(document.activeElement as HTMLButtonElement);
  const index = {
    ArrowDown: (current + 1) % buttons.length,
    ArrowUp: (current - 1 + buttons.length) % buttons.length,
    Home: 0,
    End: buttons.length - 1,
  }[event.key];
  if (index === undefined) return;
  event.preventDefault();
  buttons[index]?.focus();
}

export function focusMenuSelection(
  event: import("react").ToggleEvent<HTMLElement>,
) {
  if (event.newState === "open")
    event.currentTarget
      .querySelector<HTMLElement>('[aria-checked="true"]')
      ?.focus();
}
