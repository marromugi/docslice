import { clsx } from "clsx";
import { useProgress } from "@/hooks/documents/useProgress";
import { DetailPanel } from "./DetailPanel";
import { DocumentHeader } from "./DocumentHeader";
import { MarkdownPane } from "./MarkdownPane";
import { PageList } from "./PageList";
import { PageView } from "./PageView";
import type { DocumentScreenProps } from "./type";
import { useDocument } from "./useDocument";
import { useDocumentScreen } from "./useDocumentScreen";
import { useFeedbackDrafts } from "./useFeedbackDrafts";
import { usePage } from "./usePage";

/** One document: its pages on the left, the page's picture with its areas in the middle, the page's Markdown on the
 * right, and the document's progress, the page's doubts and the draft of feedback below. */
export function DocumentScreen({ id, page }: DocumentScreenProps) {
  const document = useDocument(id);
  const shown = usePage(id, page);
  const progress = useProgress(id);
  const screen = useDocumentScreen(id, page, document, shown);
  const drafts = useFeedbackDrafts(id, page, screen.shown);
  return (
    <div
      className={clsx(
        // layout
        "fixed inset-0 grid grid-cols-[196px_minmax(0,1fr)_460px] grid-rows-[52px_minmax(0,1fr)_236px]",
        // color
        "bg-white text-ink",
      )}
    >
      <div className="col-span-3 min-w-0">
        <DocumentHeader
          name={screen.name}
          progress={progress}
          back={screen.back}
          drafts={drafts.items.length}
          canSend={drafts.canSend}
          sending={drafts.sending}
          onSend={drafts.send}
          sent={drafts.sent}
          sendProblem={drafts.sendProblem}
          onClose={drafts.closeSent}
        />
      </div>
      <div className="row-span-2 min-h-0">
        <PageList pages={screen.pages} />
      </div>
      <div className="min-h-0 min-w-0">
        <PageView
          key={page}
          page={shown}
          title={screen.title}
          areas={screen.areaCount}
          doubts={screen.doubtCount}
          picture={screen.picture}
          doubted={screen.doubted}
          selected={screen.selected}
          onSelect={screen.select}
          boxes={drafts.boxes}
          drafts={drafts}
          onDraw={drafts.draw}
          onTakeOut={drafts.takeOutBox}
        />
      </div>
      <div className="row-span-2 min-h-0">
        <MarkdownPane page={shown} lines={screen.lines} />
      </div>
      <div className="min-h-0 min-w-0">
        <DetailPanel
          progress={progress}
          doubts={screen.doubts}
          page={page}
          areas={screen.areaNumbers}
          selected={screen.selectedArea}
          drafts={drafts}
          onAnswer={drafts.answer}
          onNote={drafts.note}
          onRemove={drafts.remove}
        />
      </div>
    </div>
  );
}
