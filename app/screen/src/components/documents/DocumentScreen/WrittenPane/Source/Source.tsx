import { Fragment, memo, useMemo, useRef } from "react";
import { blockSelector, linesOf } from "@/lib/documents/chosenWords";
import { useReviewed } from "../../useReview";
import { Threads } from "../Threads";
import type { SourceProps } from "./type";

/** One line of the document's text, a block of its own; its number is drawn beside it, outside the words that can be
 * chosen. */
const Line = memo(function Line({ n, text }: { n: number; text: string }) {
  return (
    <section
      data-from={n}
      data-to={n}
      data-what="line"
      className="relative min-h-[1lh] pl-12 whitespace-pre-wrap wrap-anywhere before:absolute before:left-0 before:w-9 before:text-right before:text-faint before:content-[attr(data-from)] before:select-none hover:bg-ground"
    >
      {text}
    </section>
  );
});

/** The document as its text is written, a line to a block, with what is said of a place under the place's last line. */
export function Source({ markdown }: SourceProps) {
  const review = useReviewed();
  const { view, writing } = review;
  const lines = useMemo(() => markdown.split("\n"), [markdown]);
  const pointed = useRef(0);
  const said = new Set((view?.comments ?? []).filter((c) => !c.sent && c.reply === 0 && c.ask === 0).map((c) => c.to));
  if (writing !== null && writing.was === null && writing.reply === 0 && writing.ask === 0) said.add(writing.place.to);
  const lineAt = (target: EventTarget) => (target instanceof Element ? target.closest<HTMLElement>(blockSelector) : null);
  return (
    <div
      onPointerOver={(event) => {
        const line = lineAt(event.target);
        if (line === null) return;
        const { from, to } = linesOf(line);
        if (from === pointed.current) return;
        pointed.current = from;
        review.pointLines(from, to);
      }}
      onClick={(event) => {
        const line = lineAt(event.target);
        if (line === null || getSelection()?.isCollapsed === false) return;
        const { from, to } = linesOf(line);
        review.pointLines(from, to, true);
      }}
      className="font-mono text-[13px]/[1.6]"
    >
      <div className="font-sans text-[15px]/[1.75]">
        <Threads from={0} to={0} />
      </div>
      {lines.map((text, i) => {
        const n = i + 1;
        return (
          <Fragment key={n}>
            <Line n={n} text={text} />
            {said.has(n) ? (
              <div className="my-2 pl-12 font-sans text-[15px]/[1.75]">
                <Threads from={n} to={n} />
                <Threads from={n} to={n} footnote />
              </div>
            ) : null}
          </Fragment>
        );
      })}
    </div>
  );
}
