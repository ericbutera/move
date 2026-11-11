export type FilterField = {
  key: string;
  type?: "search" | "datetime-local" | "activity-sport";
  disabled?: boolean;
  label: string;
  placeholder?: string;
  options?: ReadonlyArray<{ value: string; label: string }>;
};
export type FilterValues = Record<string, string>;

export function listValues(search: string, fields: readonly FilterField[]) {
  const params = new URLSearchParams(search);
  return Object.fromEntries(
    fields.map((field) => [field.key, params.get(field.key) ?? ""]),
  );
}

export function listPage(search: string) {
  const page = Number(new URLSearchParams(search).get("page"));
  return Number.isInteger(page) && page > 0 && page <= 100000 ? page : 1;
}

export function listPerPage(search: string) {
  const size = Number(new URLSearchParams(search).get("per_page"));
  return Number.isInteger(size) && size > 0 && size <= 100 ? size : 20;
}

export function listHref(path: string, values: FilterValues, page = 1) {
  const query = new URLSearchParams();
  for (const [key, value] of Object.entries(values)) {
    if (value.trim()) query.set(key, value.trim());
  }
  if (page > 1) query.set("page", String(page));
  return query.size ? `${path}?${query}` : path;
}
