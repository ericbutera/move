import { vi } from "vitest";
import { usePathname } from "next/navigation";
import SiteTemplate from "@/app/template";
import { useAuth } from "@/lib/auth";
import type { SignedInUser } from "../fixtures/auth";
import { authState } from "./auth";
import { renderWithProviders } from "./providers";

vi.mock("@/lib/auth", () => ({ useAuth: vi.fn() }));
vi.mock("next/navigation", () => ({
  usePathname: vi.fn(),
  redirect: (destination: string) => {
    throw new Error(`Redirect to ${destination}`);
  },
}));

export function renderPersonalPage(user: SignedInUser) {
  vi.mocked(usePathname).mockReturnValue("/activities");
  vi.mocked(useAuth).mockReturnValue(authState(user));
  return renderWithProviders(<SiteTemplate>Personal page</SiteTemplate>);
}

export function openSignedOutPage(pathname: string) {
  vi.mocked(usePathname).mockReturnValue(pathname);
  vi.mocked(useAuth).mockReturnValue(authState(null));
  return () => SiteTemplate({ children: "Personal page" });
}

export function renderPendingPage(pathname = "/activities") {
  vi.mocked(usePathname).mockReturnValue(pathname);
  vi.mocked(useAuth).mockReturnValue({ ...authState(null), isLoading: true });
  return renderWithProviders(<SiteTemplate>Page content</SiteTemplate>);
}
