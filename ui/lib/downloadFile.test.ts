import { afterEach, expect, test, vi } from "vitest";
import { downloadFile } from "./downloadFile";
function browserDownload() {
  const link = { href: "", download: "", click: vi.fn(), remove: vi.fn() };
  const append = vi.fn(),
    revoke = vi.fn();
  vi.stubGlobal("document", { createElement: () => link, body: { append } });
  vi.stubGlobal("URL", {
    createObjectURL: () => "blob:segment",
    revokeObjectURL: revoke,
  });
  return { link, append, revoke };
}
afterEach(() => {
  vi.unstubAllGlobals();
  vi.useRealTimers();
});
test("download retains its object URL until after clicking and removes the temporary anchor", () => {
  vi.useFakeTimers();
  const { link, append, revoke } = browserDownload();
  downloadFile("segment.gpx", new Blob(["route"]));
  expect(link.download).toBe("segment.gpx");
  expect(link.href).toBe("blob:segment");
  expect(append).toHaveBeenCalledWith(link);
  expect(link.click).toHaveBeenCalledOnce();
  expect(link.remove).toHaveBeenCalledOnce();
  expect(revoke).not.toHaveBeenCalled();
  vi.runAllTimers();
  expect(revoke).toHaveBeenCalledWith("blob:segment");
});
