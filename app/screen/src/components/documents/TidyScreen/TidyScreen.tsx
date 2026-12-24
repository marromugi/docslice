import { clsx } from "clsx";
import { useCallback, useState } from "react";
import { Breadcrumbs } from "@/components/ui/Breadcrumbs";
import { Button } from "@/components/ui/Button";
import { Note } from "@/components/ui/Note";
import { Pill } from "@/components/ui/Pill";
import { useRoute } from "@/hooks/common/useRoute";
import { usePolled } from "@/hooks/documents/usePolled";
import { readFailureMessage } from "@/lib/documents/readFailureMessage";
import { dropTidy, readTidy, type Tidy, type TidyPlace } from "@/lib/documents/tidies";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";
import { GiveUp } from "./GiveUp";
import { PageCard } from "./PageCard";
import { PagePanes } from "./PagePanes";
import { TidyPane } from "./TidyPane";
import type { Looked, TidyScreenProps } from "./type";
import { useAnswers } from "./useAnswers";

const states = {
  writing: { label: "Writing a clean copy", tone: "accent" },
  review: { label: "Waiting for your review", tone: "warning" },
  redoing: { label: "Making your changes", tone: "accent" },
  finished: { label: "Finished", tone: "success" },
  dropped: { label: "Given up", tone: "neutral" },
} as const;

/** What a page shows that was given up before the person answered. */
const unanswered = { answer: null, said: "" };

/** The clean copy a tidying wrote, on a page of its own: the pages it changed on the left, to review, and beside them the
 * one looked at. Once the review is sent, what became of each. */
export function TidyScreen({ id }: TidyScreenProps) {
  const { link } = useRoute();
  const { value: tidy, failure, change } = usePolled(useCallback((signal: AbortSignal) => readTidy(id, signal), [id]));
  const [looked, setLooked] = useState<Looked>({ of: "page", n: 1, look: null });
  const answers = useAnswers(id, tidy, change);
  const [problem, setProblem] = useState<string | null>(null);

  const answering = tidy?.state === "review";
  const documents = tidy?.documents ?? [];
  const nameOf = (document: number) => documents.find((d) => d.id === document)?.name ?? "A document deleted since";
  const shown = looked.of === "page" ? tidy?.pages.find((p) => p.n === looked.n) : undefined;
  const place: TidyPlace | undefined =
    looked.of === "noticed" ? tidy?.noticed[looked.n] : shown === undefined ? undefined : { document: shown.document, page: shown.page, words: looked.look === null ? [] : (shown.look[looked.look]?.words ?? []) };
  const document = documents.find((d) => d.id === place?.document);

  const drop = () => {
    setProblem(null);
    void dropTidy(id).then((dropped) => {
      if (dropped.ok) change(dropped.value);
      else setProblem(writeFailureMessage(dropped, "give this tidying up"));
    });
  };
  const said = problem ?? answers.problem;
  return (
    <div
      className={clsx(
        // layout: one column that scrolls, then from lg the proposals, the page and its document side by side
        "fixed inset-0 grid grid-cols-1 grid-rows-[max-content_max-content_60vh_80vh] overflow-y-auto",
        "lg:grid-cols-[minmax(320px,420px)_minmax(0,1fr)_minmax(0,1.1fr)] lg:grid-rows-[max-content_minmax(0,1fr)] lg:overflow-hidden",
        // color
        "bg-white text-ink",
      )}
    >
      <header className="col-span-full flex min-h-[52px] flex-wrap items-center gap-x-3 gap-y-1.5 border-b border-line px-4 py-2 text-[13px]">
        <Breadcrumbs trail={[{ label: "Documents", link: link({ screen: "documents" }) }, ...trailOf(tidy, link)]} current="Tidy" heading />
        {tidy === undefined ? null : <Pill tone={states[tidy.state].tone}>{states[tidy.state].label}</Pill>}
        {said === null ? null : (
          <span role="alert" className="text-error">
            {said}
          </span>
        )}
        {answering ? (
          <div className="ml-auto flex flex-wrap items-center gap-2">
            <span className="text-muted">{answers.left === 0 ? "All reviewed" : `${String(answers.left)} left to review`}</span>
            <Button type="button" tone="outline" disabled={answers.left === 0 || answers.sending} onClick={answers.keepRest}>
              Keep the rest
            </Button>
            <Button type="button" tone="accent" disabled={answers.left > 0 || answers.unreviewed.length > 0 || answers.sending} onClick={answers.send}>
              {answers.sending ? "Sending…" : "Send"}
            </Button>
          </div>
        ) : null}
        {answering && answers.unreviewed.length > 0 ? (
          <p role="status" className="w-full text-warning">
            No longer marked reviewed, so nothing can be changed there: {answers.unreviewed.join(", ")}. Mark it reviewed again, or keep its pages.
          </p>
        ) : null}
        {tidy?.state === "writing" || tidy?.state === "redoing" ? (
          <>
            {/* what a pane did for the clean copy says nothing of the changes */}
            <TidyPane key={tidy.state} id={id} redoing={tidy.state === "redoing"} />
            <GiveUp redoing={tidy.state === "redoing"} onGiveUp={drop} />
          </>
        ) : null}
      </header>
      {tidy === undefined ? (
        <div className="col-span-full p-6">{failure === null ? <Note>Loading…</Note> : <Note tone="error">{readFailureMessage(failure, "tidying")}</Note>}</div>
      ) : (
        <>
          <div className="min-h-0 overflow-auto bg-ground p-3 text-[13px] lg:border-r lg:border-line">
            {tidy.wish === "" ? null : <p className="mb-3 px-1 text-muted">Asked of this time: {tidy.wish}</p>}
            {tidy.state === "writing" ? <p className="px-1">Writing with {tidy.model === "haiku" ? "Haiku" : "Sonnet"}: {documents.map((d) => d.name).join(", ")}</p> : null}
            {tidy.state === "finished" && tidy.pages.length === 0 ? <Note>No page needed a change.</Note> : null}
            {answering ? <p className="mb-3 px-1 text-muted">Not as you hoped? &quot;Tidy&quot; again on the list, with Sonnet: these pages go back first.</p> : null}
            <ul aria-label="Changed pages" className="flex flex-col gap-2.5">
              {tidy.pages.map((p) => (
                <PageCard
                  key={p.n}
                  page={p}
                  name={nameOf(p.document)}
                  given={answering ? answers.of(p.n) : (p.answer ?? unanswered)}
                  onGive={
                    answering && !answers.sending
                      ? (given) => {
                          answers.give(p.n, given);
                          if (shown?.n !== p.n) setLooked({ of: "page", n: p.n, look: null });
                        }
                      : undefined
                  }
                  shown={shown?.n === p.n}
                  look={looked.look}
                  onLook={(look) => {
                    setLooked({ of: "page", n: p.n, look });
                  }}
                />
              ))}
            </ul>
            {tidy.noticed.length === 0 ? null : (
              <section aria-label="Noticed in the content" className="mt-5 px-1">
                <h2 className="font-semibold">Noticed in the content</h2>
                <p className="text-xs text-muted">Not changed by tidying. To have one corrected, comment on it in the document once this tidying is finished: a comment takes the reviewed mark off.</p>
                <ul className="mt-2 flex flex-col gap-3">
                  {tidy.noticed.map((n, i) => (
                    <li key={`${String(n.document)} ${String(n.page)} ${n.said}`}>
                      <button
                        type="button"
                        aria-pressed={looked.of === "noticed" && looked.n === i}
                        className="text-left hover:underline"
                        onClick={() => {
                          setLooked({ of: "noticed", n: i, look: null });
                        }}
                      >
                        {n.said}
                        <span className="block text-xs text-muted">
                          {nameOf(n.document)} p. {n.page}
                        </span>
                      </button>
                    </li>
                  ))}
                </ul>
              </section>
            )}
          </div>
          {place === undefined || document === undefined ? (
            <div className="p-6 lg:col-span-2">{place === undefined ? null : <Note>The document this is about was deleted.</Note>}</div>
          ) : (
            <PagePanes key={`${String(place.document)}/${String(place.page)}`} tidy={id} place={place} name={document.name} />
          )}
        </>
      )}
    </div>
  );
}

/** The step between the list and this page: the folder the tidying is of, or the document. */
function trailOf(tidy: Tidy | undefined, link: ReturnType<typeof useRoute>["link"]) {
  if (tidy === undefined) return [];
  if (tidy.folder !== "") return [{ label: tidy.folder, link: link({ screen: "folder", folder: tidy.folder }) }];
  const one = tidy.documents[0];
  return one === undefined ? [] : [{ label: one.name, link: link({ screen: "document", id: one.id, page: 1 }) }];
}
