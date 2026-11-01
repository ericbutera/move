const PUBLIC_PAGES = new Set(["/", "/login", "/logout"]);

export function isPublicPage(pathname: string | null) {
  return pathname !== null && PUBLIC_PAGES.has(pathname);
}
