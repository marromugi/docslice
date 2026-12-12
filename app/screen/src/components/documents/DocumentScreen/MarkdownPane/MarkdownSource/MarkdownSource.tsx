import { clsx } from "clsx";
import { numberedLines } from "./numberedLines";
import type { MarkdownSourceProps } from "./type";

/** Scrolls a line into view when it first shows as the first marked line. */
function reveal(line: HTMLLIElement | null) {
  line?.scrollIntoView({ block: "nearest" });
}

/** page.md line by line, numbered, with the given lines marked. */
export function MarkdownSource({ markdown, lines }: MarkdownSourceProps) {
  return (
    <ol className="py-2 font-mono text-xs/5">
      {numberedLines(markdown, lines).map((line) => (
        <li
          key={line.n}
          ref={line.first ? reveal : undefined}
          aria-current={line.marked ? "true" : undefined}
          className={clsx(
            // layout
            "grid grid-cols-[3rem_minmax(0,1fr)]",
            // marking
            line.marked ? "bg-selected shadow-[inset_2px_0] shadow-accent" : null,
          )}
        >
          <span className="pr-3 text-right text-faint select-none">{line.n}</span>
          <span className="pr-4 break-all whitespace-pre-wrap">{line.text}</span>
        </li>
      ))}
    </ol>
  );
}
