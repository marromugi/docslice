import { clsx } from "clsx";
import { Button } from "@/components/ui/Button";
import { Note } from "@/components/ui/Note";
import { areaKind } from "@/lib/documents/areaKind";
import type { NoteListProps } from "./type";

/** Everything in the draft, each to take out, and under it what was sent and still stands, each to take back. */
export function NoteList({ items, sent, disabled, onRemove }: NoteListProps) {
  if (items.length === 0 && sent.length === 0) {
    return <Note className="text-[13px]">Nothing is in the draft yet. Answer a doubt, select an area on the page and write a note on it, draw a box on the page, or write about the whole page over it.</Note>;
  }
  const lists = [
    { name: "The draft", tag: "Draft", items },
    { name: "Sent before", tag: "Sent", items: sent },
  ].filter((list) => list.items.length > 0);
  return (
    <div className="flex flex-col gap-2">
      {lists.map((list) => (
        <ul key={list.name} aria-label={list.name} className="flex flex-col gap-2 text-[13px]">
          {list.items.map((item) => (
            <li
              key={item.key}
              className={clsx(
                // layout
                "flex items-baseline gap-2.5",
                // spacing
                "px-2.5 py-2",
                // shape
                "rounded-md border border-line",
              )}
            >
              <span className={clsx("max-w-[45%] shrink-0 text-[11px] font-semibold", item.kind === null ? "text-muted" : areaKind(item.kind))}>{item.where}</span>
              <span className="min-w-0 flex-1 whitespace-pre-wrap">
                {item.text}
                {item.layout === undefined ? null : <span className="block">Layout: {item.layout}</span>}
                {item.overNoArea === true ? <span className="block text-[11px] text-faint">No area here now</span> : null}
              </span>
              <span className="shrink-0 text-[11px] text-faint">{list.tag}</span>
              <Button
                tone="outline"
                className="shrink-0 text-xs/4"
                disabled={disabled}
                aria-label={`Take out ${item.where}`}
                onClick={() => {
                  onRemove(item.remove);
                }}
              >
                Take out
              </Button>
            </li>
          ))}
        </ul>
      ))}
    </div>
  );
}
