export type AppConfig = { API_URL: string };

export const DEFAULT_CONFIG: AppConfig = {
  API_URL: "http://localhost:3020/api",
};

export function parseAppConfig(raw?: Partial<AppConfig>): AppConfig {
  return { API_URL: raw?.API_URL?.trim() || DEFAULT_CONFIG.API_URL };
}
