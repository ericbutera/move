"use client";

import { useState } from "react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import {
  listHref,
  listPage,
  listValues,
  type FilterField,
  type FilterValues,
} from "./listFilters";

export function useListFilters(fields: readonly FilterField[]) {
  const router = useRouter();
  const pathname = usePathname();
  const search = useSearchParams().toString();
  const values = listValues(search, fields);
  const [local, setLocal] = useState({ search, values });
  const draft = local.search === search ? local.values : values;
  function apply(next: FilterValues, page = 1) {
    router.replace(listHref(pathname, next, page), { scroll: false });
  }
  return {
    fields,
    values,
    draft,
    page: listPage(search),
    perPage: 20,
    change: (key: string, value: string) =>
      setLocal({ search, values: { ...draft, [key]: value } }),
    search: () => apply(draft),
    clear: () => {
      const empty = listValues("", fields);
      setLocal({ search, values: empty });
      apply(empty);
    },
    navigate: (page: number) => apply(values, page),
  };
}
export type ListFilters = ReturnType<typeof useListFilters>;
