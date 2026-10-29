import { parseAppConfig } from "./config";

export function getServerConfig() {
  return parseAppConfig({
    API_URL: process.env.API_URL,
    OIDC_PROVIDER_NAME: process.env.OIDC_PROVIDER_NAME,
  });
}
