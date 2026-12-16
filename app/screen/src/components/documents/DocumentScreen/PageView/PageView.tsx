import { clsx } from "clsx";
import { Button } from "@/components/ui/Button";
import { Note } from "@/components/ui/Note";
import { readFailureMessage } from "@/lib/documents/readFailureMessage";
import { takesNote } from "@/lib/documents/takesNote";
import { AreaKind } from "./AreaKind";
import { AreaNote } from "./AreaNote";
import { BoxBar } from "./BoxBar";
import { BoxInspector } from "./BoxInspector";
import { PagePicture } from "./PagePicture";
import { PageToolbar } from "./PageToolbar";
import { PageWords } from "./PageWords";
import { PageZoom } from "./PageZoom";
import { TakeBackBoxes } from "./TakeBackBoxes";
import type { PageViewProps } from "./type";
import { usePageView } from "./usePageView";
import { usePageZoom } from "./usePageZoom";

/** The page's picture with its areas framed on it and its boxes, in the draft or last sent, or why it can't be shown;
 * boxes drawn on it go straight into the draft, and the one selected is changed on the picture and in the bar above it.
 * Otherwise the bar takes the kind of the area selected and a note on it, or, with no area selected, words about the
 * whole page. */
export function PageView(props: PageViewProps) {
  const { page, title, areas, doubts, picture, doubted, selected, onSelect, selectedArea, notes, onNote, boxes, drafts, slides } = props;
  const read = page.status === "loaded" ? page.value : undefined;
  const view = usePageView({ ...props, selectedArea: selected });
  const noted = selectedArea !== null && takesNote(selectedArea) ? selectedArea : null;
  const { built } = view;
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
        {view.hint === null || boxes.length === 0 ? null : <TakeBackBoxes boxes={boxes} disabled={!drafts.ready} onTakeBack={view.takeBackBoxes} />}
      </PageToolbar>
      {view.hint === null ? null : (
        <BoxBar hint={view.hint}>
          {view.selected === null || built === undefined ? (
            <>
              {noted === null ? null : (
                <Button
                  type="button"
                  tone="outline"
                  className="mr-2 shrink-0 text-xs/4"
                  aria-label="Back to the whole page"
                  title="Back to the whole page"
                  onClick={() => {
                    onSelect(null);
                  }}
                >
                  ×
                </Button>
              )}
              {view.area === null ? null : (
                <AreaKind area={view.area.area} kind={view.area.kind} shared={view.area.shared} disabled={view.area.disabled} onKind={view.setAreaKind} />
              )}
              {noted === null ? (
                <PageWords words={view.words} disabled={!drafts.ready} onEnter={view.enterWords} />
              ) : (
                <AreaNote
                  key={noted.area.n}
                  selected={noted}
                  notes={notes}
                  disabled={!drafts.ready}
                  onNote={onNote}
                  onEnter={view.enterWords}
                  onLeave={() => {
                    onSelect(null);
                  }}
                />
              )}
            </>
          ) : (
            <BoxInspector
              key={view.selected.index}
              box={view.selected}
              boxes={boxes}
              areas={built.areas}
              disabled={!drafts.ready}
              onKind={view.setKind}
              onSaid={view.setSaid}
              onLayout={slides ? view.setLayout : null}
              onLink={view.linkSelected}
              onAs={view.setAs}
              onTakeOut={view.takeOut}
            />
          )}
        </BoxBar>
      )}
      {view.words.replaces === null ? null : (
        <Note role="status" className="border-b border-line bg-white px-4 py-2 text-xs">
          The draft now holds other words about the whole page, and changing them replaces these: {view.words.replaces}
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
          // spacing: room above for the tags over the frames at the top of the page, and right for a box's link knob
          "pt-8 pr-10 pb-6 pl-6",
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
