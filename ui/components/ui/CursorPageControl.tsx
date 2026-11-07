import Pagination from "./Pagination";
import type { useCursorPagination } from "@/lib/useCursorPagination";

type Props = {
  navigation: ReturnType<typeof useCursorPagination>;
  nextCursor?: string;
  pending: boolean;
};

export default function CursorPageControl({
  navigation,
  nextCursor,
  pending,
}: Props) {
  return (
    <Pagination
      page={navigation.page}
      disabled={pending}
      cursor={{
        knownPages: navigation.knownPages,
        hasNextPage: Boolean(nextCursor),
      }}
      onPageChange={(page) => navigation.navigate(page, nextCursor)}
    />
  );
}
