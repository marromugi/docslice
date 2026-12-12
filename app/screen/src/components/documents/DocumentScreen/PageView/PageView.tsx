import { clsx } from "clsx";
import { Note } from "@/components/ui/Note";
import { readFailureMessage } from "@/lib/documents/readFailureMessage";
import { PagePicture } from "./PagePicture";
import { PageToolbar } from "./PageToolbar";
import type { PageViewProps } from "./type";

/** The page's picture with its areas framed on it, or why it can't be shown. */
export function PageView({ page, title, areas, doubts, picture, doubted, selected, onSelect }: PageViewProps) {
  const read = page.status === "loaded" ? page.value : undefined;
  return (
    <section aria-label="Page" className="flex h-full flex-col bg-ground">
      <PageToolbar title={title} areas={areas} doubts={doubts} />
      <div
        className={clsx(
          // layout
          "min-h-0 flex-1 overflow-auto",
          // spacing: room above for the tags over the frames at the top of the page
          "px-6 pt-8 pb-6",
        )}
      >
        {page.status === "loading" ? <Note className="text-sm">Loading the page…</Note> : null}
        {page.status === "failed" ? <Note tone="error" className="text-sm">{readFailureMessage(page.failure, "page")}</Note> : null}
        {read?.state === "unbuilt" ? <Note className="text-sm">This page isn&apos;t built yet. Its picture, areas and Markdown show here once build has run on it.</Note> : null}
        {read?.state === "chartOnly" ? <Note className="text-sm">This sheet is a chart and nothing else. build draws no areas on it and keeps no picture of it.</Note> : null}
        {read?.state === "built" && !read.picture ? (
          <Note className="text-sm">This page has no picture: it was built before build kept one. Build it again to see it with its areas.</Note>
        ) : null}
        {read?.state === "built" && read.picture ? (
          <PagePicture src={picture} size={read.size} areas={read.areas} doubted={doubted} selected={selected} onSelect={onSelect} />
        ) : null}
      </div>
    </section>
  );
}
