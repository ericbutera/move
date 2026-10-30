"use client";

import { TRAINING_MENU_ID } from "@/lib/navigation";

const groups = [
  { title: "Ride Focus", pages: ["Cross Country (XC)", "Downhill (DH)"] },
  {
    title: "Segments",
    pages: ["Segments", "Segment Progress", "Segment Analysis"],
  },
  { title: "Insights", pages: ["Fitness", "Reports"] },
];

export default function TrainingMenu() {
  return (
    <>
      <button type="button" popoverTarget={TRAINING_MENU_ID}>
        Training
      </button>
      <div
        id={TRAINING_MENU_ID}
        className="z-50 w-72 max-w-[calc(100vw-1rem)] p-2 shadow-lg sm:w-[34rem]"
        popover="auto"
      >
        <ul className="menu w-full sm:menu-horizontal">
          {groups.map(({ title, pages }) => (
            <li key={title}>
              <ul>
                <li className="menu-title">{title}</li>
                {pages.map((label) => (
                  <li key={label}>
                    <button type="button" disabled>
                      {label}
                    </button>
                  </li>
                ))}
              </ul>
            </li>
          ))}
        </ul>
      </div>
    </>
  );
}
