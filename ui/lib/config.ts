export type AppConfig = { API_URL: string; OIDC_PROVIDER_NAME: string };

export const DEFAULT_CONFIG: AppConfig = {
  API_URL: "http://localhost:3020/api",
  OIDC_PROVIDER_NAME: "",
};

export function parseAppConfig(raw?: Partial<AppConfig>): AppConfig {
  return {
    API_URL: raw?.API_URL?.trim() || DEFAULT_CONFIG.API_URL,
    OIDC_PROVIDER_NAME:
      raw?.OIDC_PROVIDER_NAME?.trim() || DEFAULT_CONFIG.OIDC_PROVIDER_NAME,
  };
}
