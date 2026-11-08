import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import RefreshButton from "./RefreshButton";
test.each([false, true])(
  "refresh exposes its busy state: loading=%s",
  (loading) => {
    const html = renderToStaticMarkup(
      <RefreshButton loading={loading} onRefresh={vi.fn()} />,
    );
    expect(html).toContain(loading ? "Refreshing…" : "Refresh");
    expect(html.includes('disabled=""')).toBe(loading);
  },
);
test("a custom-labelled refresh invokes its action", () => {
  const onRefresh = vi.fn();
  const button = RefreshButton({
    loading: false,
    onRefresh,
    label: "Refresh status",
  });
  button.props.onClick();
  expect(onRefresh).toHaveBeenCalledOnce();
  expect(renderToStaticMarkup(button)).toContain("Refresh status");
});

test.each([false, true])(
  "icon refresh keeps its label and busy feedback: loading=%s",
  (loading) => {
    const html = renderToStaticMarkup(
      <RefreshButton loading={loading} onRefresh={vi.fn()} iconOnly />,
    );
    const label = loading ? "Refreshing…" : "Refresh";
    expect(html).toContain(`aria-label="${label}"`);
    expect(html).toContain(`title="${label}"`);
    expect(html).toContain(`aria-busy="${loading}"`);
    expect(html.includes('disabled=""')).toBe(loading);
    expect(html).toContain('data-icon="arrows-rotate"');
    expect(html).toContain('aria-hidden="true"');
    expect(html).not.toContain(`>${label}<`);
  },
);
