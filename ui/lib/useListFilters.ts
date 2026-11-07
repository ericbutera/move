"use client";

import { useState } from "react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import {
  listHref,
  listPage,
  listPerPage,
  listValues,
  type FilterField,
  type FilterValues,
} from "./listFilters";

export function useListFilters(fields: readonly FilterField[]) {
  const router = useRouter();
  const pathname = usePathname();
  const search = useSearchParams().toString();
  const values = listValues(search, fields);
  const perPage = listPerPage(search);
  const [local, setLocal] = useState({ search, values });
  const draft = local.search === search ? local.values : values;
  function href(next: FilterValues, page = 1) {
    const params =
      perPage === 20 ? next : { ...next, per_page: String(perPage) };
    return listHref(pathname, params, page);
  }
  function apply(next: FilterValues) {
    router.replace(href(next), { scroll: false });
  }
  return {
    fields,
    values,
    draft,
    page: listPage(search),
    perPage,
    filter: (key: string, value: string) => apply({ ...values, [key]: value }),
    change: (key: string, value: string) =>
      setLocal({ search, values: { ...draft, [key]: value } }),
    search: () => apply(draft),
    clear: () => {
      const empty = listValues("", fields);
      setLocal({ search, values: empty });
      apply(empty);
    },
    navigate: (page: number) =>
      router.push(href(values, page), { scroll: false }),
  };
}
export type ListFilters = ReturnType<typeof useListFilters>;
