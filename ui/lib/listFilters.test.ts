import { expect, test } from "vitest";
import { listHref, listPage, listPerPage, listValues } from "./listFilters";

const fields = [
  { key: "q", label: "Search" },
  { key: "disabled", label: "Status" },
];

test("lists preserve active filters across numbered pages and reset page when searching", () => {
  const values = listValues(
    "q=Rider&disabled=false&page=3&unknown=ignored",
    fields,
  );
  expect(values).toEqual({ q: "Rider", disabled: "false" });
  expect(listHref("/admin/users", values, 3)).toBe(
    "/admin/users?q=Rider&disabled=false&page=3",
  );
  expect(listHref("/admin/users", { ...values, q: " Other " })).toBe(
    "/admin/users?q=Other&disabled=false",
  );
  expect(listHref("/admin/users", listValues("", fields))).toBe("/admin/users");
});

test("list pagination accepts only bounded positive integers", () => {
  expect(listPage("page=3")).toBe(3);
  for (const page of ["0", "-1", "1.5", "NaN", "100001"])
    expect(listPage("page=" + page)).toBe(1);
});

test("shared page size parsing bounds URL values", () => {
  expect(listPerPage("per_page=5")).toBe(5);
  for (const size of ["0", "-1", "101", "abc"])
    expect(listPerPage("per_page=" + size)).toBe(20);
});
