import { vi } from "vitest";

export class ControlElement extends EventTarget {
  style: Record<string, string> = {};
  attributes = new Map<string, string>();
  children: ControlElement[] = [];
  hidden = false;
  checked = false;
  focus = vi.fn();
  remove = vi.fn();
  setAttribute(key: string, value: string) {
    this.attributes.set(key, value);
  }
  append(...children: ControlElement[]) {
    this.children.push(...children);
  }
  contains(target: ControlElement): boolean {
    return (
      target === this || this.children.some((child) => child.contains(target))
    );
  }
}

export function installControlDocument() {
  const document = Object.assign(new EventTarget(), {
    createElement: vi.fn(() => new ControlElement()),
  });
  vi.stubGlobal("document", document);
  return document;
}
