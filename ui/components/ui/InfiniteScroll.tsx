"use client";

import { useInfiniteScroll } from "@/lib/useInfiniteScroll";

type Props = {
  hasMore: boolean;
  loading: boolean;
  error: boolean;
  onLoadMore: () => void;
};

export default function InfiniteScroll(props: Props) {
  const ref = useInfiniteScroll(
    props.hasMore && !props.loading && !props.error,
    props.onLoadMore,
  );
  if (!props.hasMore) return null;
  return (
    <div ref={ref} className="flex justify-center py-4">
      <button
        type="button"
        className="btn btn-sm"
        disabled={props.loading}
        onClick={props.onLoadMore}
      >
        {props.loading ? "Loading more…" : "Load more"}
      </button>
    </div>
  );
}
