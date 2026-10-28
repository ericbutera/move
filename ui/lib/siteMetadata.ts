import type { Metadata } from "next";

const defaultSiteURL = "http://localhost:3021";
const siteName = "Move";
const siteDescription = "Your personal activity workspace";
const socialPreviewImage = "/social-preview.jpg";

function getMetadataBase() {
  const rawUrl =
    process.env.SITE_URL ??
    process.env.NEXT_PUBLIC_SITE_URL ??
    process.env.FRONTEND_URL ??
    defaultSiteURL;

  try {
    return new URL(rawUrl);
  } catch {
    return new URL(defaultSiteURL);
  }
}

export const siteMetadata: Metadata = {
  metadataBase: getMetadataBase(),
  title: siteName,
  description: siteDescription,
  applicationName: siteName,
  icons: {
    icon: [
      { url: "/favicon.ico" },
      { url: "/favicon-512.png", type: "image/png", sizes: "512x512" },
    ],
    shortcut: [{ url: "/favicon.ico" }],
    apple: [{ url: "/favicon-512.png", type: "image/png", sizes: "512x512" }],
  },
  openGraph: {
    type: "website",
    siteName,
    title: siteName,
    description: siteDescription,
    url: "/",
    images: [
      {
        url: socialPreviewImage,
        width: 1376,
        height: 768,
        alt: siteDescription,
      },
    ],
  },
  twitter: {
    card: "summary_large_image",
    title: siteName,
    description: siteDescription,
    images: [socialPreviewImage],
  },
};
