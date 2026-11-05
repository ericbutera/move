import "maplibre-gl/dist/maplibre-gl.css";
import { headers } from "next/headers";
import { hasForwardedSession } from "@/lib/forwardedSession";
import type { ReactNode } from "react";
import Providers from "../components/Providers";
import { getServerConfig } from "../lib/serverConfig";
import { siteMetadata } from "../lib/siteMetadata";
import { requestContextFromHeaders } from "../lib/trace-context";
import "./globals.css";
import "@fortawesome/fontawesome-svg-core/styles.css";
import { config as fontAwesomeConfig } from "@fortawesome/fontawesome-svg-core";
fontAwesomeConfig.autoAddCss = false;

export const dynamic = "force-dynamic";
export const metadata = siteMetadata;

export default async function RootLayout({
  children,
}: {
  children: ReactNode;
}) {
  const config = getServerConfig();
  const requestHeaders = new Headers(await headers());
  const requestContext = requestContextFromHeaders(requestHeaders);
  return (
    <html
      lang="en"
      suppressHydrationWarning
      data-request-context={JSON.stringify(requestContext)}
    >
      <body className="bg-base-200 text-base-content antialiased">
        <Providers
          config={config}
          hasSession={hasForwardedSession(requestHeaders)}
        >
          {children}
        </Providers>
      </body>
    </html>
  );
}
