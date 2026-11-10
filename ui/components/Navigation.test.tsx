import { expect, test, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { expectMarkup } from "@/tests/markup";
import Navigation from "./Navigation";
const auth = vi.hoisted(() => ({
  user: { id: "owner" } as { id: string; is_admin?: boolean } | null,
}));
vi.mock("@/lib/auth", () => ({ useAuth: () => ({ user: auth.user }) }));
vi.mock("@/lib/useThemePreference", () => ({
  useThemePreference: () => ({ theme: "light", setTheme: vi.fn() }),
}));

test("uses Bike's nested responsive menus and embedded result destinations", () => {
  auth.user = { id: "owner" };
  const html = renderToStaticMarkup(<Navigation />);
  expectMarkup(html, [
    "megamenu",
    'popoverTarget="move-nav-training-menu"',
    'popoverTarget="move-nav-reports-menu"',
    'popoverTarget="move-nav-account-menu"',
    'href="/activities"',
    'href="/heatmap"',
    'href="/segments"',
    'href="/segments/analysis"',
    'href="/segments/progress"',
    'href="/fitness"',
    'href="/reports/summary"',
  ]);
  for (const destination of ["/leaderboards", "/achievements"])
    expect(html).not.toContain(destination);
});

test("signed-out navigation offers sign-in without protected destinations", () => {
  auth.user = null;
  const html = renderToStaticMarkup(<Navigation />);
  expect(html).toContain("Sign in");
  expect(html).not.toContain('href="/segments"');
});

test("only administrators receive the admin navigation destination", () => {
  auth.user = { id: "admin", is_admin: true };
  expect(renderToStaticMarkup(<Navigation />)).toContain('href="/admin"');
  auth.user = { id: "rider", is_admin: false };
  expect(renderToStaticMarkup(<Navigation />)).not.toContain('href="/admin"');
});
