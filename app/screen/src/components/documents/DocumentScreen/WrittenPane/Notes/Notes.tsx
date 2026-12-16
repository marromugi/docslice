import { useReviewed } from "../../useReview";
import { Threads } from "../Threads";
import { WrittenMarkdown } from "../WrittenMarkdown";

/** The document's footnotes, numbered as their marks are. */
export function Notes() {
  const review = useReviewed();
  const notes = review.view?.notes ?? [];
  if (notes.length === 0) return null;
  return (
    <div className="mt-8 border-t border-line pt-4">
      {notes.map(({ line, text }, i) => (
        <div key={line}>
          <section
            data-from={line}
            data-to={line}
            data-what="note"
            onPointerEnter={() => {
              review.pointLines(line, line);
            }}
            onClick={() => {
              review.pointLines(line, line, true);
            }}
            className="mb-2 flex gap-2.5 pr-10"
          >
            <span data-added className="font-semibold text-accent">
              [{i + 1}]
            </span>
            <div>
              <WrittenMarkdown markdown={text} inside />
            </div>
          </section>
          <Threads from={line} to={line} footnote />
        </div>
      ))}
    </div>
  );
}
