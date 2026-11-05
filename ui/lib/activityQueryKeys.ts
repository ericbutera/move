import type { apiClient } from "./apiClient";
type Api = ReturnType<typeof apiClient>;
export function activityCollectionKeys(api: Api) {
  return [
    api.queryOptions("get", "/fitness").queryKey,
    api.queryOptions("get", "/maps/heatmap").queryKey,
    api.queryOptions("get", "/activities").queryKey,
    api.queryOptions("get", "/uploads/activities").queryKey,
    api
      .queryOptions("get", "/segments/{id}/efforts", {
        params: { path: { id: "" } },
      })
      .queryKey.slice(0, 2),
    api
      .queryOptions("get", "/segments/{id}/comparison", {
        params: { path: { id: "" }, query: { efforts: "" } },
      })
      .queryKey.slice(0, 2),
  ];
}
export function activityDetailKeys(api: Api, id: string) {
  return [
    api.queryOptions("get", "/activities/{id}", { params: { path: { id } } })
      .queryKey,
    api.queryOptions("get", "/activities/{id}/route", {
      params: { path: { id } },
    }).queryKey,
    ...activityAnalysisKeys(api, id),
  ];
}

export function activityAnalysisKeys(api: Api, id: string) {
  const params = { path: { id } };
  return [
    api.queryOptions("get", "/activities/{id}/analysis", { params }).queryKey,
    api.queryOptions("get", "/activities/{id}/map", { params }).queryKey,
    api.queryOptions("get", "/activities/{id}/segments", { params }).queryKey,
    [
      ...api
        .queryOptions("get", "/activities/{id}/segments/{segment_id}/efforts", {
          params: { path: { id, segment_id: "" } },
        })
        .queryKey.slice(0, 2),
      { params },
    ],
  ];
}
