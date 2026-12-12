import { clsx } from "clsx";
import { Note } from "@/components/ui/Note";
import { readFailureMessage } from "@/lib/documents/readFailureMessage";
import { PageListItem } from "./PageListItem";
import type { PageListProps } from "./type";

/** The document's pages, each a link to it. */
export function PageList({ pages }: PageListProps) {
  return (
    <nav
      aria-label="Pages"
      className={clsx(
        // layout
        "h-full overflow-auto",
        // spacing
        "py-2",
        // shape and color
        "border-r border-line bg-ground",
      )}
    >
      {pages.status === "loading" ? <Note className="px-3 text-[13px]">Loading…</Note> : null}
      {pages.status === "failed" ? (
        <Note tone="error" className="px-3 text-[13px]">
          {readFailureMessage(pages.failure, "document")}
        </Note>
      ) : null}
      {pages.status === "loaded" && pages.value.length === 0 ? (
        <Note className="px-3 text-[13px]">No pages yet. They show here once slicing the document in Claude Code has begun.</Note>
      ) : null}
      {pages.status === "loaded" ? (
        <ol>
          {pages.value.map((item) => (
            <PageListItem key={item.n} item={item} />
          ))}
        </ol>
      ) : null}
    </nav>
  );
}
