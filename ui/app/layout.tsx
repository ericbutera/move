import { headers } from "next/headers";
import Script from "next/script";
import type { ReactNode } from "react";
import Providers from "../components/Providers";
import { serializeScriptValue } from "../lib/scriptSerialization";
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
  const requestContext = requestContextFromHeaders(
    new Headers(await headers()),
  );
  return (
    <html lang="en" suppressHydrationWarning>
      <body className="bg-base-200 text-base-content antialiased">
        <Script
          id="request-context"
          strategy="beforeInteractive"
          dangerouslySetInnerHTML={{
            __html: `window.__REQUEST_CONTEXT__=${serializeScriptValue(requestContext)};`,
          }}
        />
        <Providers config={config}>{children}</Providers>
      </body>
    </html>
  );
}
