import { clsx } from "clsx";
import { useCallback, type CSSProperties } from "react";
import { pageFileUrl } from "@/lib/documents/pictureUrl";
import { useProgress } from "@/hooks/documents/useProgress";
import { DetailPanel } from "./DetailPanel";
import { DocumentHeader } from "./DocumentHeader";
import { MarkdownPane } from "./MarkdownPane";
import { PageList } from "./PageList";
import { PageView } from "./PageView";
import { WidthHandle } from "./WidthHandle";
import type { DocumentScreenProps } from "./type";
import { useDocument } from "./useDocument";
import { useDocumentScreen } from "./useDocumentScreen";
import { useFeedbackDrafts } from "./useFeedbackDrafts";
import { useMarkdownWidth } from "./useMarkdownWidth";
import { usePage } from "./usePage";

/** One document: its pages on the left, the page's picture with its areas in the middle, the page's Markdown on the
 * right, and the document's progress, the page's doubts and the draft of feedback below. Narrower windows put the
 * Markdown under the rest, and a phone puts every part under the one before. */
export function DocumentScreen({ id, page }: DocumentScreenProps) {
  const document = useDocument(id);
  const { page: shown, edit } = usePage(id, page);
  const progress = useProgress(id);
  const screen = useDocumentScreen(id, page, document, shown);
  const drafts = useFeedbackDrafts(id, page, screen.shown);
  const markdownWidth = useMarkdownWidth();
  const files = useCallback((name: string) => pageFileUrl(id, page, name), [id, page]);
  const widthStyle: CSSProperties & { "--markdown-width"?: string } =
    markdownWidth.width === null ? {} : { "--markdown-width": `${String(markdownWidth.width)}px` };
  return (
    <div
      className={clsx(
        // layout: one column that scrolls, on a phone
        "fixed inset-0 grid grid-cols-1 grid-rows-[max-content_160px_max-content_280px_70vh] overflow-y-auto",
        // layout from md: the pages beside the page and its details, the Markdown under them
        "md:grid-cols-[196px_minmax(0,1fr)] md:grid-rows-[52px_max-content_280px_70vh]",
        // layout from lg: the mock's three columns in the window, the side ones narrower until xl; the Markdown as wide
        // as it was dragged, leaving the page 320px
        "lg:grid-cols-[176px_minmax(0,1fr)_min(var(--markdown-width,360px),calc(100%_-_496px))] lg:grid-rows-[52px_minmax(0,1fr)_236px] lg:overflow-hidden",
        "xl:grid-cols-[196px_minmax(0,1fr)_min(var(--markdown-width,460px),calc(100%_-_516px))]",
        // color
        "bg-white text-ink",
      )}
      style={widthStyle}
    >
      <div className="col-span-full min-h-[52px] min-w-0">
        <DocumentHeader
          name={screen.name}
          progress={progress}
          trail={screen.trail}
          drafts={drafts.items.length}
          canSend={drafts.canSend}
          sending={drafts.sending}
          onSend={drafts.send}
          sent={drafts.sent}
          sendProblem={drafts.sendProblem}
          onClose={drafts.closeSent}
        />
      </div>
      {/* contain-size: a long list scrolls in its rows instead of making them taller */}
      <div className="min-h-0 contain-size md:row-span-2">
        <PageList pages={screen.pages} />
      </div>
      <div className="min-h-64 min-w-0 lg:min-h-0">
        <PageView
          key={page}
          page={shown}
          title={screen.title}
          areas={screen.areaCount}
          doubts={screen.doubtCount}
          picture={screen.picture}
          slides={screen.slides}
          doubted={screen.doubted}
          selected={screen.selected}
          onSelect={screen.select}
          selectedArea={screen.selectedArea}
          notes={drafts.onAreas}
          onNote={drafts.note}
          boxes={drafts.boxes}
          words={drafts.onPage}
          areaKinds={drafts.areaKinds}
          drafts={drafts}
          onDraw={drafts.draw}
          onChange={drafts.changeBox}
          onTakeOut={drafts.takeOutBox}
          onWords={drafts.sayOfPage}
          onAreaKind={drafts.setAreaKind}
          onTakeBackBoxes={drafts.takeBackBoxes}
        />
      </div>
      <div className="relative row-start-5 min-h-0 min-w-0 md:col-span-2 md:row-start-4 lg:col-span-1 lg:col-start-3 lg:row-span-2 lg:row-start-2">
        <WidthHandle width={markdownWidth.width} {...markdownWidth.handle} />
        <MarkdownPane n={page} page={shown} lines={screen.lines} files={files} onSave={edit} />
      </div>
      <div className="min-h-0 min-w-0">
        <DetailPanel
          progress={progress}
          doubts={screen.doubts}
          page={page}
          areas={screen.areaNumbers}
          selected={screen.selectedArea}
          boxes={drafts.boxes.length}
          drafts={drafts}
          onAnswer={drafts.answer}
          onNote={drafts.note}
          onOrder={drafts.order}
          onRemove={drafts.remove}
        />
      </div>
    </div>
  );
}
