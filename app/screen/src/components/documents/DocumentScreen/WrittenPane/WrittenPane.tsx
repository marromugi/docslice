import { clsx } from "clsx";
import { useMemo, useRef } from "react";
import { Button } from "@/components/ui/Button";
import { Menu } from "@/components/ui/Menu";
import { Note } from "@/components/ui/Note";
import { readFailureMessage } from "@/lib/documents/readFailureMessage";
import { useReviewed } from "../useReview";
import { Notes } from "./Notes";
import { Questions } from "./Questions";
import { Sent } from "./Sent";
import { Threads } from "./Threads";
import { useChosen } from "./useChosen";
import { useDocumentMenu } from "./useDocumentMenu";
import { useHighlights } from "./useHighlights";
import { MenuContext } from "./useMenu";
import { prose, WrittenMarkdown } from "./WrittenMarkdown";
import { PageFilesContext } from "./WrittenMarkdown/pageFiles";
import type { WrittenPaneProps } from "./type";

const wholePage = { from: 0, to: 0, what: "", quote: "", nth: 0 };

/** What was written of the page, with what is said of it in its place: comments under what they are about, the agent's
 * questions first, and the threads of what was sent before last. */
export function WrittenPane({ files, children }: WrittenPaneProps) {
  const review = useReviewed();
  const { view, failure, writing } = review;
  const article = useRef<HTMLElement>(null);
  const chosen = useChosen(article, view?.body);
  const { menu, onContextMenu, openAt } = useDocumentMenu(article, review);
  useHighlights(article, view, review.strong, writing?.place ?? null);
  const opener = useMemo(() => ({ openAt }), [openAt]);
  return (
    <section aria-label="Document" className="flex h-full min-h-0 flex-col border-t border-line lg:border-t-0 lg:border-l">
      <div className="flex h-10 shrink-0 items-center gap-3 border-b border-line px-4 text-[13px] whitespace-nowrap">
        <h2 className="font-semibold">Document</h2>
        <span className="ml-auto truncate text-xs text-faint">Select text or right-click to comment</span>
        <Button
          type="button"
          tone="outline"
          disabled={view == null}
          onClick={() => {
            review.write(wholePage);
          }}
        >
          Comment on the page
        </Button>
      </div>
      {review.problem === null ? null : (
        <Note tone="error" role="alert" className="border-b border-line px-4 py-2 text-[13px]">
          {review.problem}
        </Note>
      )}
      <article ref={article} onContextMenu={onContextMenu} className={clsx("min-h-0 flex-1 overflow-auto", "pt-6 pr-5 pb-[40vh] pl-8", "*:max-w-[46em]", prose)}>
        {failure !== null && view === undefined ? <Note tone="error">{readFailureMessage(failure, "page")}</Note> : null}
        {failure === null && view === undefined ? <Note>Loading…</Note> : null}
        {view === null ? children : null}
        {view == null ? null : (
          <MenuContext value={opener}>
            <PageFilesContext value={files}>
              <Questions />
              <Threads from={0} to={0} />
              <WrittenMarkdown markdown={view.body} />
              <Notes />
              <Sent />
            </PageFilesContext>
          </MenuContext>
        )}
      </article>
      {chosen === null || writing !== null || menu !== null ? null : (
        <Button
          type="button"
          tone="accent"
          onPointerDown={(event) => {
            event.preventDefault(); // the words stay chosen
          }}
          onClick={() => {
            review.write(chosen.place);
            getSelection()?.removeAllRanges();
          }}
          className="fixed z-10 shadow-md"
          style={{ left: Math.min(Math.max(8, chosen.x - 60), window.innerWidth - 110), top: Math.min(chosen.y + 8, window.innerHeight - 44) }}
        >
          Comment
        </Button>
      )}
      {menu === null ? null : <Menu {...menu} />}
    </section>
  );
}
