import { clsx } from "clsx";
import { useReviewed } from "../../useReview";
import type { CardProps } from "./type";

/** What is said of one place, under the place's own words; pointing at it lights the place. */
export function Card({ about, children }: CardProps) {
  const review = useReviewed();
  const label = about.quote !== "" ? about.quote : about.from === 0 && about.what === "" ? null : `The whole ${about.what === "" ? "passage" : about.what}`;
  return (
    <div
      data-added
      onPointerEnter={() => {
        review.pointComment(about);
      }}
      onPointerLeave={review.leave}
      className={clsx(
        // layout
        "mr-10 mb-4",
        // shape and color
        "rounded-xl border border-line bg-white shadow-sm",
        // spacing
        "px-3.5 py-3",
        // typography
        "text-sm/relaxed",
      )}
    >
      {label === null ? null : (
        <button
          type="button"
          title="Show in the file"
          onFocus={() => {
            review.pointComment(about, true);
          }}
          onClick={() => {
            review.pointComment(about, true);
          }}
          onBlur={review.leave}
          className={clsx(
            // layout
            "mb-2 block max-h-20 w-full overflow-auto",
            // shape
            "border-l-[3px] border-mark-strong pl-2",
            // typography
            "text-left text-xs whitespace-pre-line text-muted hover:text-accent focus:text-accent",
          )}
        >
          {label}
        </button>
      )}
      {children}
    </div>
  );
}
