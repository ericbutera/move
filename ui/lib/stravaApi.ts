import { apiClient } from "./apiClient";

export async function getStravaConnection(apiURL: string) {
  const { data } = await apiClient(apiURL).GET("/account/strava");
  if (!data) throw new Error("Strava connection response is missing.");
  return data;
}

export async function connectStrava(apiURL: string) {
  const { data } = await apiClient(apiURL).POST("/account/strava/connect");
  if (!data) throw new Error("Strava connection response is missing.");
  return data.url;
}

export async function disconnectStrava(apiURL: string) {
  await apiClient(apiURL).DELETE("/account/strava");
}
