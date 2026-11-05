import { vi } from "vitest";
export class MapFixture {
  handlers = new Map<string, () => void>();
  addControl = vi.fn();
  addSource = vi.fn();
  addLayer = vi.fn();
  fitBounds = vi.fn();
  remove = vi.fn();
  on(event: string, callback: () => void) {
    this.handlers.set(event, callback);
  }
  emit(event: string) {
    this.handlers.get(event)?.();
  }
}
