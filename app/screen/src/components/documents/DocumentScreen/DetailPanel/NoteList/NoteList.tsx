import { clsx } from "clsx";
import { Button } from "@/components/ui/Button";
import { Note } from "@/components/ui/Note";
import type { NoteListProps } from "./type";

/** Everything in the draft, each to take out. */
export function NoteList({ items, disabled, onRemove }: NoteListProps) {
  if (items.length === 0) return <Note className="text-[13px]">Nothing is in the draft yet. Write over the page what to improve, or click a line number of page.md to comment on it.</Note>;
  return (
    <ul aria-label="The draft" className="flex flex-col gap-2 text-[13px]">
      {items.map((item) => (
        <li
          key={item.id}
          className={clsx(
            // layout
            "flex items-baseline gap-2.5",
            // spacing
            "px-2.5 py-2",
            // shape
            "rounded-md border border-line",
          )}
        >
          <span className="max-w-[45%] shrink-0 text-[11px] font-semibold text-muted">{item.where}</span>
          <span className="min-w-0 flex-1 whitespace-pre-wrap">{item.text}</span>
          <Button
            tone="outline"
            className="shrink-0 text-xs/4"
            disabled={disabled}
            aria-label={`Take out ${item.where}`}
            onClick={() => {
              onRemove(item.id);
            }}
          >
            Take out
          </Button>
        </li>
      ))}
    </ul>
  );
}
