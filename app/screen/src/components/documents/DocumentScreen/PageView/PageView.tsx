import { clsx } from "clsx";
import { Note } from "@/components/ui/Note";
import { readFailureMessage } from "@/lib/documents/readFailureMessage";
import { DrawnBoxForm } from "./DrawnBoxForm";
import { PagePicture } from "./PagePicture";
import { PageToolbar } from "./PageToolbar";
import { SelectedBox } from "./SelectedBox";
import type { PageViewProps } from "./type";
import { usePageView } from "./usePageView";

/** The page's picture with its areas framed on it and the boxes drawn in the draft, or why it can't be shown; and
 * drawing a new box on it, to put in the draft with a kind and a note. */
export function PageView({ page, title, areas, doubts, picture, doubted, selected, onSelect, boxes, drafts, onDraw, onTakeOut }: PageViewProps) {
  const read = page.status === "loaded" ? page.value : undefined;
  const view = usePageView(boxes, onDraw, onTakeOut);
  const canDraw = drafts.loaded && read?.state === "built" && read.picture;
  return (
    <section aria-label="Page" className="flex h-full flex-col bg-ground" onKeyDown={view.onKeyDown}>
      <PageToolbar
        title={title}
        areas={areas}
        doubts={doubts}
        drawing={view.drawing}
        canDraw={canDraw}
        onDraw={view.toggleDrawing}
      />
      {view.drawing ? (
        <Note role="status" className="border-b border-line bg-white px-4 py-2.5 text-[13px]">
          Drag over the page from one corner of the box to the other. Escape stops.
        </Note>
      ) : null}
      {view.pending !== null && read?.state === "built" ? (
        <DrawnBoxForm
          letter={view.letter}
          at={view.pending}
          boxes={boxes}
          areas={read.areas}
          disabled={!drafts.ready}
          onAdd={view.add}
          onCancel={view.cancel}
        />
      ) : null}
      {view.selected === null ? null : <SelectedBox box={view.selected} disabled={!drafts.ready} onTakeOut={view.takeOut} />}
      {drafts.pageSaveProblem === null ? null : (
        <Note tone="error" className="border-b border-line bg-white px-4 py-2.5 text-[13px]">
          {drafts.pageSaveProblem}
        </Note>
      )}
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
          <PagePicture
            src={picture}
            size={read.size}
            areas={read.areas}
            doubted={doubted}
            selected={selected}
            onSelect={onSelect}
            drawn={view.drawn}
            selectedBox={view.selected?.index ?? null}
            onSelectBox={view.select}
            drawing={view.drawing}
            pending={view.pending}
            onDrawn={view.onDrawn}
          />
        ) : null}
      </div>
    </section>
  );
}
