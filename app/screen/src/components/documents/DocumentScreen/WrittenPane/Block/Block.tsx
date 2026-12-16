import { clsx } from "clsx";
import { useReviewed } from "../../useReview";
import { Threads } from "../Threads";
import type { BlockProps } from "./type";

/** A block of the document: pointing at it lights where it comes from in the file. Its comments go under it. */
export function Block({ children, node, "data-from": from = 0, "data-to": to = 0, "data-end": end = to, "data-start": start = from, "data-what": what = "paragraph" }: BlockProps) {
  const review = useReviewed();
  if (node?.tagName !== "section" || from === 0) return children;
  const show = () => {
    review.pointLines(from, to);
  };
  return (
    <>
      <section
        data-from={from}
        data-to={to}
        data-what={what}
        onPointerEnter={show}
        onFocus={show}
        onClick={() => {
          review.pointLines(from, to, true);
        }}
        className={clsx(
          // layout
          "group/block relative mb-4 pr-10",
          // a line at its side while it is pointed at
          "before:absolute before:inset-y-0 before:-left-4 before:w-[3px] before:rounded-sm hover:before:bg-accent/30 focus-within:before:bg-accent/30",
        )}
      >
        {children}
        <button
          data-added
          type="button"
          aria-label={`Comment on this ${what}`}
          title={`Comment on this ${what}`}
          onClick={(event) => {
            event.stopPropagation();
            review.write({ from, to, what, quote: "", nth: 0 });
          }}
          className={clsx(
            // layout
            "absolute top-0 right-0 size-7",
            // shape and color
            "rounded-md border border-control-line bg-white text-lg/none text-muted hover:bg-ground",
            // in sight while the block is pointed at or it is reached by key, and always where nothing can be pointed at
            "opacity-0 group-hover/block:opacity-100 focus-visible:opacity-100 [@media(hover:none)]:opacity-70",
          )}
        >
          +
        </button>
      </section>
      <Threads from={start} to={end} />
    </>
  );
}
