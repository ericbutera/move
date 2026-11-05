"use client";

import { paginationButtons, type PaginationOptions } from "@/lib/pagination";

type Props = PaginationOptions & {
  disabled?: boolean;
  onPageChange: (page: number) => void;
};

export default function Pagination(props: Props) {
  const buttons = paginationButtons(props);
  if (buttons.length === 0) return null;
  return (
    <nav className="mt-4 flex justify-center" aria-label="Pagination">
      <fieldset disabled={props.disabled} className="join">
        {buttons.map((button) => (
          <button
            key={button.label}
            type="button"
            aria-label={button.label}
            aria-current={button.current ? "page" : undefined}
            className={`join-item btn btn-sm ${button.current ? "btn-active" : ""}`}
            onClick={() => {
              if (!button.current) props.onPageChange(button.target);
            }}
          >
            {button.text}
          </button>
        ))}
      </fieldset>
    </nav>
  );
}
