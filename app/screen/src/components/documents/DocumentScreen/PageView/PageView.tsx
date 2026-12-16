import { clsx } from "clsx";
import { Button } from "@/components/ui/Button";
import { Note } from "@/components/ui/Note";
import { readFailureMessage } from "@/lib/documents/readFailureMessage";
import { BoxBar } from "./BoxBar";
import { PagePicture } from "./PagePicture";
import { PageToolbar } from "./PageToolbar";
import { PageZoom } from "./PageZoom";
import type { PageViewProps } from "./type";
import { usePageView } from "./usePageView";
import { usePageZoom } from "./usePageZoom";
import { WordsField } from "./WordsField";

/** The page's picture with its areas framed on it, or why it can't be shown, and over it the field for what to improve: of
 * the whole page, or of the box selected. Boxes drawn on the picture go straight into the draft. */
export function PageView(props: PageViewProps) {
  const { page, title, areas, doubts, picture, doubted, selected, onSelect, drafts } = props;
  const read = page.status === "loaded" ? page.value : undefined;
  const view = usePageView(props);
  const { built, comment } = view;
  // Taken apart: the React Compiler's lint reads every field of an object one field of which is a ref as a ref.
  const { scale, percent, canZoomIn, canZoomOut, zoomIn, zoomOut, fit, zoomBy, panBy, scroller, scrollerRef, stageRef, onKeyDown } = usePageZoom(picture);
  return (
    <section aria-label="Page" className="flex h-full flex-col bg-ground">
      <PageToolbar title={title} areas={areas} doubts={doubts}>
        {built?.picture === true ? (
          <PageZoom
            percent={percent}
            canZoomIn={canZoomIn}
            canZoomOut={canZoomOut}
            onZoomIn={zoomIn}
            onZoomOut={zoomOut}
            onFit={fit}
          />
        ) : null}
      </PageToolbar>
      {view.hint === null ? null : (
        <BoxBar hint={view.hint}>
          {comment === null || view.selected === null ? (
            <WordsField
              key="page"
              name="What to improve on the page"
              placeholder="What to improve on the whole page, e.g. write the steps as a numbered list"
              words={view.words}
              disabled={!drafts.ready}
              onFocus={view.enterWords}
              onBlur={view.keepWords}
            />
          ) : (
            <>
              <WordsField
                key={view.selected.index}
                name={`Comment on box ${view.selected.letter}`}
                placeholder="What to improve here, e.g. this text is on the line, not in the box beside it"
                words={comment}
                disabled={!drafts.ready}
                autoFocus={comment.begun}
                onBlur={comment.keep}
                onEscape={() => {
                  comment.keep();
                  view.select(null);
                }}
              />
              <Button
                type="button"
                tone="outline"
                className="shrink-0 text-xs/4"
                disabled={!drafts.ready}
                onMouseDown={(event) => {
                  // The comment keeps the focus: losing it would save the comment, and disable this button under the click.
                  event.preventDefault();
                }}
                onClick={view.takeOut}
              >
                Take out box {view.selected.letter}
              </Button>
            </>
          )}
        </BoxBar>
      )}
      {view.words.replaces === null ? null : (
        <Note role="status" className="border-b border-line bg-white px-4 py-2 text-xs">
          The draft now holds other words about this page, and changing them replaces these: {view.words.replaces}
        </Note>
      )}
      {drafts.pageSaveProblem === null ? null : (
        <Note tone="error" className="border-b border-line bg-white px-4 py-2.5 text-[13px]">
          {drafts.pageSaveProblem}
        </Note>
      )}
      <div
        ref={scrollerRef}
        onKeyDown={onKeyDown}
        className={clsx(
          // layout
          "min-h-0 flex-1 overflow-auto",
          // spacing: room above for the tags over the frames at the top of the page, and right for a box's handles
          "pt-8 px-6 pb-6",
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
            boxes={drafts.boxes}
            selectedBox={view.selected?.index ?? null}
            onSelectBox={view.select}
            canDraw={view.canDraw}
            canEdit={view.canEdit}
            onDraw={view.draw}
            onReshape={view.reshape}
            onTakeOut={view.takeOut}
            scale={scale}
            stageRef={stageRef}
            scroller={scroller}
            onZoom={zoomBy}
            onPan={panBy}
          />
        ) : null}
      </div>
    </section>
  );
}
