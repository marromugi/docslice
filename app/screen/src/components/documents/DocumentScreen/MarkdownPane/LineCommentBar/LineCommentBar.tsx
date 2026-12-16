import { clsx } from "clsx";
import { WordsField } from "@/components/documents/DocumentScreen/PageView/WordsField";
import { Button } from "@/components/ui/Button";
import { Note } from "@/components/ui/Note";
import { linesName } from "@/lib/documents/linesName";
import type { LineCommentBarProps } from "./type";

/** The bar under page.md's source: the comment on the lines chosen. */
export function LineCommentBar({ chosen, disabled }: LineCommentBarProps) {
  const name = linesName(chosen.piece);
  return (
    <div
      className={clsx(
        // layout
        "flex shrink-0 flex-col gap-1.5",
        // spacing
        "px-4 py-2",
        // shape and color
        "border-t border-line bg-white text-[13px]",
      )}
    >
      <div className="flex items-center justify-between gap-2">
        <span className="text-xs font-semibold text-muted">Comment on {name}</span>
        <Button
          type="button"
          tone="outline"
          className="shrink-0 text-xs/4"
          disabled={chosen.drafted ? disabled : false}
          aria-label={chosen.drafted ? `Take out the comment on ${name}` : `Cancel the comment on ${name}`}
          onMouseDown={(event) => {
            // The field keeps the focus: losing it would save the comment, and disable this button under the click.
            event.preventDefault();
          }}
          onClick={chosen.takeOut}
        >
          {chosen.drafted ? "Take out" : "Cancel"}
        </Button>
      </div>
      {chosen.current ? null : (
        <Note className="max-h-16 overflow-auto text-xs whitespace-pre-wrap">page.md has changed there since. The comment is on: {chosen.piece.text}</Note>
      )}
      {chosen.problem === null ? (
        <div className="flex">
          <WordsField
            name={`Comment on ${name}`}
            placeholder="What to improve here, e.g. make this a heading"
            words={chosen.words}
            disabled={disabled}
            autoFocus={chosen.begun}
            onBlur={chosen.keep}
            onEscape={() => {
              chosen.keep();
              chosen.close();
            }}
          />
        </div>
      ) : (
        <Note role="status" className="text-xs">
          {chosen.problem}
        </Note>
      )}
    </div>
  );
}
