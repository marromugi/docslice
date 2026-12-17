import { clsx } from "clsx";
import { Icon } from "@/components/ui/Icon";
import { useReviewed } from "../../useReview";
import { Composer } from "../Composer";
import type { SaidProps } from "./type";

const tool = "grid size-6 place-items-center rounded hover:bg-ground focus-visible:outline-2 focus-visible:outline-accent";

/** One thing the person said: with ways to change it before it is sent. */
export function Said({ comment }: SaidProps) {
  const review = useReviewed();
  if (review.writing?.was?.id === comment.id && !comment.sent) return <Composer />;
  return (
    <div className="group/said not-first:mt-1.5 not-first:border-t not-first:border-ground not-first:pt-1.5">
      <div className="flex items-start justify-between gap-3">
        <p className="wrap-anywhere whitespace-pre-wrap">{comment.said}</p>
        {comment.sent ? null : (
          <span
            className={clsx(
              // layout
              "flex shrink-0",
              // in sight while pointed at or reached by key, and always where nothing can be pointed at
              "opacity-0 group-hover/said:opacity-100 focus-within:opacity-100 [@media(hover:none)]:opacity-100",
            )}
          >
            <button
              type="button"
              aria-label="Edit"
              title="Edit"
              className={tool}
              onClick={() => {
                review.edit(comment);
              }}
            >
              <Icon name="edit" />
            </button>
            <button
              type="button"
              aria-label="Delete"
              title="Delete"
              className={tool}
              onClick={() => {
                review.remove(comment);
              }}
            >
              <Icon name="drop" />
            </button>
          </span>
        )}
      </div>
    </div>
  );
}
