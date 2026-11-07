import { expect, test } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import DataGrid from "./GenericDataGrid";
import GenericList from "./GenericList";
import type { ListFilters } from "@/lib/useListFilters";

const columns = [
  {
    key: "name",
    header: "Name",
    render: (row: { id: string; name: string }) => row.name,
  },
  {
    key: "actions",
    header: "Actions",
    render: () => <button type="button">Inspect</button>,
  },
];
const rows = [{ id: "one", name: "Rider" }];
const filters: ListFilters = {
  fields: [{ key: "q", label: "Search users" }],
  values: { q: "" },
  draft: { q: "" },
  page: 1,
  perPage: 20,
  change: () => undefined,
  filter: () => undefined,
  search: () => undefined,
  clear: () => undefined,
  navigate: () => undefined,
};

const query = {
  isPending: false,
  isFetching: false,
  error: null,
  refetch: () => undefined,
};

test("shared list contains card, filters, search clear refresh, grid and numbered pagination", () => {
  const html = renderToStaticMarkup(
    <GenericList
      title="Users"
      filters={filters}
      query={query}
      rows={rows}
      pagination={{ page: 1, per_page: 20, total: 50, total_pages: 3 }}
      rowKey={(row) => row.id}
      columns={columns}
      emptyMessage="No users."
    />,
  );
  for (const text of [
    "card bg-base-100",
    "Search users",
    "Search",
    "Clear",
    "Refresh list",
    "table-zebra",
    "Pagination",
    "Inspect",
  ])
    expect(html).toContain(text);
  expect(html.indexOf("<form")).toBeLessThan(html.indexOf("<table"));
  expect(html.indexOf(">Clear<")).toBeLessThan(
    html.indexOf('aria-label="Refresh list"'),
  );
  expect(html.indexOf(">Rider<")).toBeLessThan(html.indexOf(">Inspect<"));
});

test("grid loading error and empty states are explicit", () => {
  const props = {
    rows: [],
    columns,
    rowKey: (row: { id: string }) => row.id,
    label: "Users",
    emptyMessage: "No users.",
  };
  expect(renderToStaticMarkup(<DataGrid {...props} pending />)).toContain(
    "Loading",
  );
  expect(
    renderToStaticMarkup(
      <DataGrid {...props} error={new Error("Unavailable")} />,
    ),
  ).toContain('role="alert"');
  expect(renderToStaticMarkup(<DataGrid {...props} />)).toContain("No users.");
});
