"use client";
import Link from "next/link";
import SegmentNavigationLinks from "./SegmentNavigationLinks";
import { TRAINING_MENU_ID, closeNavPopovers } from "@/lib/navigation";

export default function TrainingMenu() {
  return (
    <>
      <button type="button" popoverTarget={TRAINING_MENU_ID}>
        Training
      </button>
      <div
        id={TRAINING_MENU_ID}
        popover="auto"
        className="z-50 w-72 max-w-[calc(100vw-1rem)] p-2 shadow-lg sm:w-[34rem]"
      >
        <ul className="menu w-full sm:menu-horizontal">
          <li>
            <SegmentNavigationLinks />
          </li>
          <li>
            <ul>
              <li className="menu-title">Insights</li>
              <li>
                <Link href="/fitness" onClick={closeNavPopovers}>
                  Fitness
                </Link>
              </li>
            </ul>
          </li>
        </ul>
      </div>
    </>
  );
}
