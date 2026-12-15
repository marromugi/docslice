import { clsx } from "clsx";
import { Note } from "@/components/ui/Note";
import { readFailureMessage } from "@/lib/documents/readFailureMessage";
import { AreaKind } from "./AreaKind";
import { BoxBar } from "./BoxBar";
import { BoxInspector } from "./BoxInspector";
import { PagePicture } from "./PagePicture";
import { PageToolbar } from "./PageToolbar";
import { PageWords } from "./PageWords";
import { TakeBackBoxes } from "./TakeBackBoxes";
import type { PageViewProps } from "./type";
import { usePageView } from "./usePageView";

/** The page's picture with its areas framed on it and its boxes, in the draft or last sent, or why it can't be shown;
 * boxes drawn on it go straight into the draft, and the one selected is changed on the picture and in the bar above it, which otherwise takes words about the whole page, after the kind of the area selected. */
export function PageView(props: PageViewProps) {
  const { page, title, areas, doubts, picture, doubted, selected, onSelect, boxes, drafts, slides } = props;
  const read = page.status === "loaded" ? page.value : undefined;
  const view = usePageView({ ...props, selectedArea: selected });
  const { built } = view;
  return (
    <section aria-label="Page" className="flex h-full flex-col bg-ground">
      <PageToolbar title={title} areas={areas} doubts={doubts}>
        {view.hint === null || boxes.length === 0 ? null : <TakeBackBoxes boxes={boxes} disabled={!drafts.ready} onTakeBack={view.takeBackBoxes} />}
      </PageToolbar>
      {view.hint === null ? null : (
        <BoxBar hint={view.hint}>
          {view.selected === null || built === undefined ? (
            <>
              {view.area === null ? null : (
                <AreaKind area={view.area.area} kind={view.area.kind} shared={view.area.shared} disabled={view.area.disabled} onKind={view.setAreaKind} />
              )}
              <PageWords words={view.words} disabled={!drafts.ready} onEnter={view.enterWords} />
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
          />
        ) : null}
      </div>
    </section>
  );
}
