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
import { readView, type View } from "@/lib/documents/readView";
import { readBefore } from "@/lib/documents/tidies";
import type { PagePanesProps } from "./type";
import { usePlaceWords } from "./usePlaceWords";

const panel = "tidy-panel";
const tabId = (key: "source" | "before") => `tidy-tab-${key}`;

/** What was written of a page, its notes below. */
function Written({ view }: { view: View }) {
  if (!view.written) return <Note>This page has no document.</Note>;
  return (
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
  );
}

/** A page's document as it is now beside the page as it looks in the file, or its document before the tidying; the place
 * is marked in the first two. */
export function PagePanes({ tidy, place, name }: PagePanesProps) {
  const { document: id, page } = place;
  const words = useSame(place.words);
  const { link } = useRoute();
  const pages = usePolled(useCallback((signal: AbortSignal) => readDocument(id, signal), [id]));
  const { value: view, failure } = usePolled(useCallback((signal: AbortSignal) => readView(id, page, signal), [id, page]));
  const files = useCallback((path: string) => pageFileUrl(id, page, path), [id, page]);
  const before = usePolled(useCallback((signal: AbortSignal) => readBefore(tidy, id, page, signal), [tidy, id, page]));
  const [tab, setTab] = useState<"source" | "before">("source");
  const article = useRef<HTMLElement>(null);
  const found = useMemo(
    () =>
      view === undefined
        ? []
        : linesWith(view, words).flatMap((at, i) => (at === null ? [] : [{ ...at, words: words[i] ?? "" }])),
    [view, words],
  );
  const lines = useSame(found);
  usePlaceWords(article, lines, view?.body ?? "");
  const light = useSame({ spots: found.flatMap(({ from, to }) => view?.spots.slice(from - 1, to).flat() ?? []), bring: "pane" as const });
  const summary = pages.value?.pages.find(({ n }) => n === page);
  const said = (failed: typeof failure) => (failed === null ? <Note>Loading…</Note> : <Note tone="error">{readFailureMessage(failed, "page")}</Note>);
  return (
    <PageFilesContext value={files}>
      <div className="flex min-h-0 min-w-0 flex-col">
        <Tabs
          label="Compare with"
          tabs={[
            { key: "source", label: "Source" },
            { key: "before", label: "Before" },
          ]}
          selected={tab}
          onSelect={setTab}
          panel={panel}
          tabId={tabId}
        />
        <div id={panel} role="tabpanel" aria-labelledby={tabId(tab)} className="min-h-0 flex-1">
          {tab === "source" ? (
            <OriginalPane page={page} title={summary === undefined ? name : `${name}  ${pageTitle(summary)}`} picture={pictureUrl(id, page)} ratio={summary?.ratio ?? 1} light={light} />
          ) : (
            <article aria-label="Before" className={clsx("h-full overflow-auto px-6 pt-5 pb-[20vh]", prose)}>
              {before.value === undefined ? said(before.failure) : <Written view={before.value} />}
            </article>
          )}
        </div>
      </div>
      <section aria-label="Document" className="flex min-h-0 min-w-0 flex-col border-t border-line lg:border-t-0 lg:border-l">
        <div className="flex h-10 shrink-0 items-center justify-between gap-3 border-b border-line px-4 text-[13px]">
          <h2 className="font-semibold">Now</h2>
          <a {...link({ screen: "document", id, page })} className="text-accent hover:underline">
            Open document
          </a>
        </div>
        <article ref={article} className={clsx("min-h-0 flex-1 overflow-auto px-6 pt-5 pb-[20vh]", prose)}>
          {view === undefined ? said(failure) : <Written view={view} />}
        </article>
      </section>
    </PageFilesContext>
  );
}
