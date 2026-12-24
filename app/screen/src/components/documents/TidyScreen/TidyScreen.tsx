import { clsx } from "clsx";
import { useCallback, useState } from "react";
import { CommandLine } from "@/components/documents/CommandLine";
import { Breadcrumbs } from "@/components/ui/Breadcrumbs";
import { Button } from "@/components/ui/Button";
import { Note } from "@/components/ui/Note";
import { Pill } from "@/components/ui/Pill";
import { TextArea } from "@/components/ui/TextArea";
import { useRoute } from "@/hooks/common/useRoute";
import { usePolled } from "@/hooks/documents/usePolled";
import { readFailureMessage } from "@/lib/documents/readFailureMessage";
import { dropTidy, readTidy, type Tidy, type TidyPlace } from "@/lib/documents/tidies";
import { makeCommand } from "@/lib/documents/tidyCommand";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";
import { GiveUp } from "./GiveUp";
import { PagePanes } from "./PagePanes";
import { PlaceChoice } from "./PlaceChoice";
import { ProposalCard } from "./ProposalCard";
import { card } from "./ProposalCard/ProposalCard";
import type { Looked, TidyScreenProps } from "./type";
import { useAnswers } from "./useAnswers";

const states = {
  looking: { label: "Looking for proposals", tone: "accent" },
  proposed: { label: "Waiting for your answer", tone: "warning" },
  making: { label: "Making changes", tone: "accent" },
  finished: { label: "Finished", tone: "success" },
  dropped: { label: "Given up", tone: "neutral" },
} as const;

/** What a proposal shows that was given up before the person answered. */
const unanswered = { answer: null, option: 0, except: [], said: "" };

/** What a tidying proposes, on a page of its own: the proposals to answer on the left, and beside them the page each is
 * about. Once the answers are sent, what became of each. */
export function TidyScreen({ id }: TidyScreenProps) {
  const { link } = useRoute();
  const { value: tidy, failure, change } = usePolled(useCallback((signal: AbortSignal) => readTidy(id, signal), [id]));
  const [looked, setLooked] = useState<Looked>({ of: "proposal", n: 1, place: 0 });
  const answers = useAnswers(id, tidy, (sent) => {
    change(sent);
    if (looked.of === "own") setLooked({ of: "proposal", n: 1, place: 0 });
  });
  const [problem, setProblem] = useState<string | null>(null);

  const answering = tidy?.state === "proposed";
  const documents = tidy?.documents ?? [];
  const proposal = looked.of === "proposal" ? tidy?.proposals.find((p) => p.n === looked.n) : undefined;
  const own = looked.of === "own" ? answers.own.find((o) => o.key === looked.n) : undefined;
  const place: TidyPlace | undefined = looked.of === "noticed" ? tidy?.noticed[looked.n] : (own?.place ?? proposal?.places[looked.place]);
  const document = documents.find((d) => d.id === place?.document);
  const option = proposal === undefined ? undefined : proposal.options[(proposal.answer ?? answers.of(proposal.n)).option - 1];
  const made = proposal === undefined || proposal.own ? null : (option?.example ?? proposal.example);
  const placeOf = (of: Looked["of"], n: number) => (looked.of === of && looked.n === n ? looked.place : null);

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
            <span className="text-muted">{answers.left === 0 ? "All answered" : `${String(answers.left)} left to answer`}</span>
            <Button type="button" tone="outline" disabled={answers.left === 0 || answers.sending} onClick={answers.makeRest}>
              Make the rest
            </Button>
            <Button type="button" tone="accent" disabled={answers.left > 0 || answers.unreviewed.length > 0 || answers.sending} onClick={answers.send}>
              {answers.sending ? "Sending…" : "Send"}
            </Button>
          </div>
        ) : null}
        {answering && answers.unreviewed.length > 0 ? (
          <p role="status" className="w-full text-warning">
            No longer marked reviewed, so nothing can be changed there: {answers.unreviewed.join(", ")}. Mark it reviewed again, or skip what is for it.
          </p>
        ) : null}
        {tidy?.state === "making" ? (
          <div role="status" className="flex w-full flex-wrap items-center gap-2">
            <span>To have the changes made, paste this line into Claude Code, unless it is making them already:</span>
            <CommandLine command={makeCommand(id)} />
          </div>
        ) : null}
        {tidy?.state === "looking" ? <p className="w-full text-muted">Claude is reading the documents. What it proposes shows here.</p> : null}
        {tidy?.state === "looking" || tidy?.state === "making" ? (
          <GiveUp making={tidy.state === "making"} onGiveUp={drop} />
        ) : null}
      </header>
      {tidy === undefined ? (
        <div className="col-span-full p-6">{failure === null ? <Note>Loading…</Note> : <Note tone="error">{readFailureMessage(failure, "tidying")}</Note>}</div>
      ) : (
        <>
          <div className="min-h-0 overflow-auto bg-ground p-3 text-[13px] lg:border-r lg:border-line">
            {tidy.wish === "" ? null : <p className="mb-3 px-1 text-muted">Asked of this time: {tidy.wish}</p>}
            {tidy.state === "looking" ? <p className="px-1">Reading: {documents.map((d) => d.name).join(", ")}</p> : null}
            {tidy.state === "finished" && tidy.proposals.length === 0 ? <Note>There was nothing to propose.</Note> : null}
            <ul aria-label="Proposals" className="flex flex-col gap-2.5">
              {tidy.proposals.map((p) => (
                <ProposalCard
                  key={p.n}
                  proposal={p}
                  documents={documents}
                  given={answering ? answers.of(p.n) : (p.answer ?? unanswered)}
                  onGive={
                    answering && !answers.sending
                      ? (given) => {
                          answers.give(p.n, given);
                        }
                      : undefined
                  }
                  looked={placeOf("proposal", p.n)}
                  onLook={(at) => {
                    setLooked({ of: "proposal", n: p.n, place: at });
                  }}
                />
              ))}
              {(answering ? answers.own : []).map((o) => (
                <li key={o.key} aria-label="Your own" className={clsx(card, placeOf("own", o.key) === null ? "border-line" : "border-accent ring-1 ring-accent")}>
                  <p className="text-sm font-semibold">Your own</p>
                  <PlaceChoice
                    places={[o.place]}
                    documents={documents}
                    looked={placeOf("own", o.key)}
                    onLook={() => {
                      setLooked({ of: "own", n: o.key, place: 0 });
                    }}
                    except={[]}
                  />
                  <TextArea
                    aria-label="What to change"
                    autoFocus={o.said === ""}
                    placeholder="What to change on this page"
                    rows={3}
                    className="mt-2"
                    disabled={answers.sending}
                    value={o.said}
                    onChange={(event) => {
                      answers.write(o.key, event.target.value);
                    }}
                  />
                  <Button
                    type="button"
                    tone="outline"
                    className="mt-2"
                    disabled={answers.sending}
                    onClick={() => {
                      answers.remove(o.key);
                    }}
                  >
                    Remove
                  </Button>
                </li>
              ))}
            </ul>
            {answering && place !== undefined && document !== undefined ? (
              <Button
                type="button"
                tone="outline"
                className="mt-2.5 w-full text-center"
                disabled={answers.sending}
                onClick={() => {
                  answers.add({ document: place.document, page: place.page, words: [] });
                }}
              >
                Add one of your own for p. {place.page}
              </Button>
            ) : null}
            {tidy.noticed.length === 0 ? null : (
              <section aria-label="Noticed in the content" className="mt-5 px-1">
                <h2 className="font-semibold">Noticed in the content</h2>
                <p className="text-xs text-muted">Not changed by tidying. To have one corrected, comment on it in the document once this tidying is finished: a comment takes the reviewed mark off.</p>
                <ul className="mt-2 flex flex-col gap-3">
                  {tidy.noticed.map((n, i) => (
                    <li key={`${String(n.document)} ${String(n.page)} ${n.said}`}>
                      {n.said}
                      <PlaceChoice
                        places={[n]}
                        documents={documents}
                        looked={placeOf("noticed", i)}
                        onLook={() => {
                          setLooked({ of: "noticed", n: i, place: 0 });
                        }}
                        except={[]}
                      />
                    </li>
                  ))}
                </ul>
              </section>
            )}
          </div>
          {place === undefined || document === undefined ? (
            <div className="p-6 lg:col-span-2">{place === undefined ? null : <Note>The document this is about was deleted.</Note>}</div>
          ) : (
            <PagePanes key={`${String(place.document)}/${String(place.page)}`} place={place} name={document.name} made={made} />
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
