import { clsx } from "clsx";
import { type CSSProperties, useCallback, useState } from "react";
import { Note } from "@/components/ui/Note";
import { useRoute } from "@/hooks/common/useRoute";
import { usePolled } from "@/hooks/documents/usePolled";
import type { ProgressState } from "@/hooks/documents/useProgresses";
import { pageTitle } from "@/lib/documents/pageTitle";
import { pageFileUrl, pictureUrl } from "@/lib/documents/pictureUrl";
import { readDocument } from "@/lib/documents/readDocument";
import { readFailureMessage } from "@/lib/documents/readFailureMessage";
import { sliceCommand } from "@/lib/documents/sliceCommand";
import { DocumentHeader } from "./DocumentHeader";
import { NotWritten } from "./NotWritten";
import { OriginalPane } from "./OriginalPane";
import { PageList } from "./PageList";
import { PaneStatus } from "./PaneStatus";
import { pageItems } from "./pageItems";
import type { DocumentScreenProps } from "./type";
import { useDocumentWidth } from "./useDocumentWidth";
import { useEditing } from "./useEditing";
import { ReviewContext, useReview } from "./useReview";
import { useReviewedMark } from "./useReviewedMark";
import { useSending } from "./useSending";
import { WidthHandle } from "./WidthHandle";
import { WrittenPane } from "./WrittenPane";
import type { Shown } from "./WrittenPane/type";

/** One document: its pages on the left, the page as it looks in the file in the middle, and what was written of it on
 * the right, to comment on. Narrower windows put what was written under the page. */
export function DocumentScreen({ id, page }: DocumentScreenProps) {
  const { link } = useRoute();
  const read = useCallback((signal: AbortSignal) => readDocument(id, signal), [id]);
  const { value: shown, failure, change } = usePolled(read);
  const review = useReview(id, page);
  const editing = useEditing(id, page, review.change);
  const unfinished = () => editing.unfinished() || review.unfinished();
  const sending = useSending(id, unfinished);
  const reviewed = useReviewedMark(shown, change);
  const width = useDocumentWidth();
  const [tab, setTab] = useState<Shown>("preview");
  const files = useCallback((path: string) => pageFileUrl(id, page, path), [id, page]);

  const progress: ProgressState = failure !== null ? { status: "failed", failure } : shown === undefined ? { status: "loading" } : { status: "loaded", progress: shown.progress };
  const folder = shown?.document.folder ?? "";
  const summary = shown?.pages.find(({ n }) => n === page);
  const guarded = (to: ReturnType<typeof link>) => {
    return {
      ...to,
      onClick: (event: Parameters<typeof to.onClick>[0]) => {
        if (unfinished()) event.preventDefault();
        else to.onClick(event);
      },
    };
  };
  const linkTo = (n: number) => guarded(link({ screen: "document", id, page: n }));
  const widthStyle: CSSProperties & { "--document-width"?: string } = width.width === null ? {} : { "--document-width": `${String(width.width)}px` };

  return (
    <div
      className={clsx(
        // layout: one column that scrolls, on a phone
        "fixed inset-0 grid grid-cols-1 grid-rows-[max-content_160px_60vh_80vh] overflow-y-auto",
        // layout from md: the pages beside the page, what was written under it
        "md:grid-cols-[196px_minmax(0,1fr)] md:grid-rows-[52px_minmax(0,2fr)_minmax(0,3fr)] md:overflow-hidden",
        // layout from lg: three columns, the last as wide as it was dragged, leaving the page 320px
        "lg:grid-cols-[196px_minmax(0,1fr)_min(var(--document-width,50%),calc(100%_-_516px))] lg:grid-rows-[52px_minmax(0,1fr)]",
        // color
        "bg-white text-ink",
      )}
      style={widthStyle}
    >
      <div className="col-span-full min-h-[52px] min-w-0">
        <DocumentHeader
          name={shown?.document.name ?? null}
          progress={progress}
          trail={[{ label: "Documents", link: guarded(link({ screen: "documents" })) }, ...(folder === "" ? [] : [{ label: folder, link: guarded(link({ screen: "folder", folder })) }])]}
          reviewed={reviewed}
          sending={sending}
          pane={<PaneStatus id={id} onSentAgain={sending.close} />}
          command={shown === undefined || shown.document.file === "" ? null : sliceCommand(shown.document.file, shown.document.work)}
        />
      </div>
      {shown === undefined || shown.pages.length === 0 ? (
        <div className="col-span-full p-6 md:row-span-full md:row-start-2">
          {shown !== undefined ? <NotWritten document={shown.document} progress={shown.progress} /> : failure === null ? <Note>Loading…</Note> : <Note tone="error">{readFailureMessage(failure, "document")}</Note>}
        </div>
      ) : (
        <ReviewContext value={review}>
          {/* contain-size: a long list scrolls in its row instead of making it taller */}
          <div className="min-h-0 contain-size md:row-span-2 lg:row-span-1">
            <PageList pages={pageItems(id, shown.pages, page, linkTo)} />
          </div>
          <div className="min-h-0 min-w-0">
            <OriginalPane key={page} page={page} title={summary === undefined ? "" : pageTitle(summary)} picture={pictureUrl(id, page)} ratio={summary?.ratio ?? 1} light={review.light} />
          </div>
          <div className="relative min-h-0 min-w-0">
            <WidthHandle width={width.width} {...width.handle} />
            <WrittenPane key={page} files={files} shown={tab} onShow={setTab} editing={editing}>
              <NotWritten document={shown.document} progress={shown.progress} left={summary === undefined || summary.written ? undefined : summary.hidden ? "hidden" : summary.left ? "blank" : undefined} />
            </WrittenPane>
          </div>
        </ReviewContext>
      )}
    </div>
  );
}
