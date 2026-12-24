import { clsx } from "clsx";
import { useCallback, useMemo, useRef, useState } from "react";
import { OriginalPane } from "@/components/documents/DocumentScreen/OriginalPane";
import { prose, WrittenMarkdown } from "@/components/documents/DocumentScreen/WrittenPane/WrittenMarkdown";
import { PageFilesContext } from "@/components/documents/DocumentScreen/WrittenPane/WrittenMarkdown/pageFiles";
import { Note } from "@/components/ui/Note";
import { Tabs } from "@/components/ui/Tabs";
import { useRoute } from "@/hooks/common/useRoute";
import { useSame } from "@/hooks/common/useSame";
import { usePolled } from "@/hooks/documents/usePolled";
import { linesWith } from "@/lib/documents/linesWith";
import { pageTitle } from "@/lib/documents/pageTitle";
import { pageFileUrl, pictureUrl } from "@/lib/documents/pictureUrl";
import { readDocument } from "@/lib/documents/readDocument";
import { readFailureMessage } from "@/lib/documents/readFailureMessage";
import { readView } from "@/lib/documents/readView";
import type { PagePanesProps } from "./type";
import { usePlaceWords } from "./usePlaceWords";

const panel = "tidy-panel";
const tabId = (key: "now" | "made") => `tidy-tab-${key}`;

/** The page a change would be made on as it looks in the file, and its document as it is now, with the place marked in
 * both; or a few lines as they would be. */
export function PagePanes({ place, name, made }: PagePanesProps) {
  const { document: id, page } = place;
  const words = useSame(place.words);
  const { link } = useRoute();
  const pages = usePolled(useCallback((signal: AbortSignal) => readDocument(id, signal), [id]));
  const { value: view, failure } = usePolled(useCallback((signal: AbortSignal) => readView(id, page, signal), [id, page]));
  const files = useCallback((path: string) => pageFileUrl(id, page, path), [id, page]);
  const [tab, setTab] = useState<"now" | "made">("now");
  const shown = made === null ? "now" : tab;
  const article = useRef<HTMLElement>(null);
  const found = useMemo(
    () =>
      view === undefined
        ? []
        : words.flatMap((w) => {
            const at = linesWith(view, w);
            return at === null ? [] : [{ ...at, words: w }];
          }),
    [view, words],
  );
  const lines = useSame(shown === "made" ? [] : found);
  usePlaceWords(article, lines);
  const light = useSame({ spots: found.flatMap(({ from, to }) => view?.spots.slice(from - 1, to).flat() ?? []), bring: true });
  const summary = pages.value?.pages.find(({ n }) => n === page);
  return (
    <>
      <div className="min-h-0 min-w-0">
        <OriginalPane page={page} title={summary === undefined ? name : `${name}  ${pageTitle(summary)}`} picture={pictureUrl(id, page)} ratio={summary?.ratio ?? 1} light={light} />
      </div>
      <section aria-label="Document" className="flex min-h-0 min-w-0 flex-col border-t border-line lg:border-t-0 lg:border-l">
        <div className="flex h-10 shrink-0 items-center justify-between gap-3 border-b border-line px-4 text-[13px]">
          <h2 className="font-semibold">Document</h2>
          <a {...link({ screen: "document", id, page })} className="text-accent hover:underline">
            Open document
          </a>
        </div>
        <Tabs label="Show the document" tabs={made === null ? [{ key: "now", label: "Now" }] : [{ key: "now", label: "Now" }, { key: "made", label: "If made" }]} selected={shown} onSelect={setTab} panel={panel} tabId={tabId} />
        <article ref={article} id={panel} role="tabpanel" aria-labelledby={tabId(shown)} className={clsx("min-h-0 flex-1 overflow-auto px-6 pt-5 pb-[20vh]", prose)}>
          <PageFilesContext value={files}>
            {shown === "made" && made !== null ? (
              <>
                <p className="mb-3 text-xs text-muted">A few lines, as they would be</p>
                {made === "" ? <Note>No example came with this.</Note> : <WrittenMarkdown markdown={made} inside />}
              </>
            ) : view !== undefined ? (
              view.written ? (
                <>
                  <WrittenMarkdown markdown={view.body} plain />
                  {view.notes.length === 0 ? null : (
                    <div className="mt-8 border-t border-line pt-4">
                      {view.notes.map(({ line, text }, i) => (
                        <section key={line} data-from={line} data-to={line} className="mb-2 flex gap-2.5">
                          <span data-added className="font-semibold text-accent">
                            [{i + 1}]
                          </span>
                          <div>
                            <WrittenMarkdown markdown={text} inside />
                          </div>
                        </section>
                      ))}
                    </div>
                  )}
                </>
              ) : (
                <Note>This page has no document.</Note>
              )
            ) : failure === null ? (
              <Note>Loading…</Note>
            ) : (
              <Note tone="error">{readFailureMessage(failure, "page")}</Note>
            )}
          </PageFilesContext>
        </article>
      </section>
    </>
  );
}
