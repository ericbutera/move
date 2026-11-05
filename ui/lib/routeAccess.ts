const PUBLIC_PAGES = new Set(["/", "/login", "/logout"]);

export function isPublicPage(pathname: string | null) {
  return pathname !== null && PUBLIC_PAGES.has(pathname);
}

export function isRacePage(pathname: string | null) {
  return pathname !== null && /^\/segments\/[^/]+\/race\/?$/.test(pathname);
}
