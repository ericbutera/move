import type { apiClient } from "./apiClient";
export function segmentResultKeys(
  api: ReturnType<typeof apiClient>,
  id: string,
) {
  const params = { path: { id } };
  return [
    api.queryOptions("get", "/segments/{id}", { params }).queryKey,
    api.queryOptions("get", "/segments/{id}/route", { params }).queryKey,
    api.queryOptions("get", "/segments/{id}/builder-source", { params })
      .queryKey,
    api.queryOptions("get", "/segments/{id}/efforts", { params }).queryKey,
    api.queryOptions("get", "/segments/{id}/yearly-bests", { params }).queryKey,
    api.queryOptions("get", "/segments/{id}/splits", { params }).queryKey,
    [
      ...api
        .queryOptions("get", "/segments/{id}/comparison", {
          params: { ...params, query: { efforts: "" } },
        })
        .queryKey.slice(0, 2),
      { params },
    ],
  ];
}
