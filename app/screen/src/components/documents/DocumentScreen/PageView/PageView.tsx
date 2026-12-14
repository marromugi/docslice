import { clsx } from "clsx";
import { Note } from "@/components/ui/Note";
import { readFailureMessage } from "@/lib/documents/readFailureMessage";
import { BoxBar } from "./BoxBar";
import { BoxInspector } from "./BoxInspector";
import { PagePicture } from "./PagePicture";
import { PageToolbar } from "./PageToolbar";
import type { PageViewProps } from "./type";
import { usePageView } from "./usePageView";

/** The page's picture with its areas framed on it and the boxes drawn in the draft, or why it can't be shown; boxes
 * drawn on it go straight into the draft, and the one selected is changed on the picture and in the bar above it. */
export function PageView({ page, title, areas, doubts, picture, doubted, selected, onSelect, boxes, drafts, onDraw, onChange, onTakeOut }: PageViewProps) {
  const read = page.status === "loaded" ? page.value : undefined;
  const built = read?.state === "built" ? read : undefined;
  const view = usePageView({ boxes, drafts, pictured: built?.picture === true, onDraw, onChange, onTakeOut });
  return (
    <section aria-label="Page" className="flex h-full flex-col bg-ground">
      <PageToolbar title={title} areas={areas} doubts={doubts} />
      {view.hint === null ? null : (
        <BoxBar hint={view.hint}>
          {view.selected === null || built === undefined ? null : (
            <BoxInspector
              key={view.selected.index}
              box={view.selected}
              boxes={boxes}
              areas={built.areas}
              disabled={!drafts.ready}
              onKind={view.setKind}
              onSaid={view.setSaid}
              onLink={view.linkSelected}
              onAs={view.setAs}
              onTakeOut={view.takeOut}
            />
          )}
        </BoxBar>
      )}
      {drafts.pageSaveProblem === null ? null : (
        <Note tone="error" className="border-b border-line bg-white px-4 py-2.5 text-[13px]">
          {drafts.pageSaveProblem}
        </Note>
      )}
      <div
        className={clsx(
          // layout
          "min-h-0 flex-1 overflow-auto",
          // spacing: room above for the tags over the frames at the top of the page, and right for a box's link knob
          "px-6 pt-8 pb-6",
        )}
      >
        {page.status === "loading" ? <Note className="text-sm">Loading the page…</Note> : null}
        {page.status === "failed" ? <Note tone="error" className="text-sm">{readFailureMessage(page.failure, "page")}</Note> : null}
        {read?.state === "unbuilt" ? <Note className="text-sm">This page isn&apos;t built yet. Its picture, areas and Markdown show here once build has run on it.</Note> : null}
        {read?.state === "chartOnly" ? <Note className="text-sm">This sheet is a chart and nothing else. build draws no areas on it and keeps no picture of it.</Note> : null}
        {built !== undefined && !built.picture ? (
          <Note className="text-sm">This page has no picture: it was built before build kept one. Build it again to see it with its areas.</Note>
        ) : null}
        {built?.picture === true ? (
          <PagePicture
            src={picture}
            size={built.size}
            areas={built.areas}
            doubted={doubted}
            selected={selected}
            onSelect={onSelect}
            boxes={boxes}
            selectedBox={view.selected?.index ?? null}
            onSelectBox={view.select}
            canDraw={view.canDraw}
            canEdit={view.canEdit}
            onDraw={view.draw}
            onReshape={view.reshape}
            onLink={view.link}
            onUnlink={view.unlink}
            onTakeOut={view.takeOut}
          />
        ) : null}
      </div>
    </section>
  );
}
