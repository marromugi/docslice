import { clsx } from "clsx";
import { Button } from "@/components/ui/Button";
import { Pill } from "@/components/ui/Pill";
import { TextArea } from "@/components/ui/TextArea";
import { PlaceChoice } from "../PlaceChoice";
import type { ProposalCardProps } from "./type";

const answers = [
  { answer: "make", label: "Make it", past: "Taken" },
  { answer: "skip", label: "Skip", past: "Skipped" },
  { answer: "change", label: "Change it…", past: "Taken, changed" },
] as const;

// relative holds what is hidden from sight but read aloud: placed by the page, it would make the page itself scroll
export const card = clsx("relative rounded-lg border bg-white px-3.5 py-3 text-[13px]");

const note = clsx("mt-2 rounded-[5px] bg-warning-ground px-2 py-1 text-xs text-warning");

/** Moves to a box the person just asked for. */
function focusOnce(box: HTMLTextAreaElement | null) {
  box?.focus();
}

/** One proposal: what and why, on which pages, and the person's answer; once sent, what became of it. */
export function ProposalCard({ proposal, documents, given, onGive, looked, onLook }: ProposalCardProps) {
  const { n, what, why, options, places, own, result, said } = proposal;
  const option = options[given.option - 1];
  const extra = option?.note ?? "";
  const sent = answers.find((a) => a.answer === given.answer);
  return (
    <li aria-label={`Proposal ${String(n)}`} className={clsx(card, looked === null ? "border-line" : "border-accent ring-1 ring-accent")}>
      <button
        type="button"
        className="flex w-full gap-2 text-left text-sm font-semibold"
        onClick={() => {
          onLook(looked ?? 0);
        }}
      >
        <span className="text-faint">{n}</span>
        <span className="wrap-anywhere">{what}</span>
      </button>
      {own ? <p className="mt-1 text-muted">You asked for this.</p> : <p className="mt-1 text-muted">{why}</p>}
      <PlaceChoice
        places={places}
        documents={documents}
        looked={looked}
        onLook={onLook}
        except={given.except}
        onExcept={
          onGive === undefined
            ? undefined
            : (except) => {
                onGive({ except });
              }
        }
      />
      {proposal.note === "" ? null : <p className={note}>{proposal.note}</p>}
      {options.length === 0 ? null : (
        <fieldset className="mt-2" disabled={onGive === undefined}>
          <legend className="sr-only">How to make it</legend>
          {options.map((o, i) => (
            <label key={o.name} className="flex items-baseline gap-1.5">
              <input
                type="radio"
                name={`option-${String(n)}`}
                checked={given.option === i + 1}
                onChange={() => {
                  onGive?.({ option: i + 1 });
                  onLook(looked ?? 0);
                }}
              />
              {o.name}
            </label>
          ))}
          {extra === "" ? null : <p className={note}>{extra}</p>}
        </fieldset>
      )}
      {onGive === undefined ? (
        <div className="mt-2.5 flex flex-wrap items-center gap-2">
          {given.answer === null ? <Pill>Not answered</Pill> : null}
          {given.answer === "skip" ? <Pill>Skipped</Pill> : null}
          {given.answer !== null && given.answer !== "skip" ? (
            <>
              {own ? null : <span className="text-muted">{sent?.past}</span>}
              {result === "" ? <Pill tone="accent">Not made yet</Pill> : result === "made" ? <Pill tone="success">Made</Pill> : <Pill tone="warning">Not made</Pill>}
            </>
          ) : null}
          {given.said === "" ? null : <p className="w-full">{given.said}</p>}
          {said === "" ? null : <p className="w-full text-muted">{said}</p>}
        </div>
      ) : (
        <>
          <div role="group" aria-label={`Answer to ${String(n)}`} className="mt-2.5 flex flex-wrap gap-1.5">
            {answers.map(({ answer, label }) => (
              <Button
                key={answer}
                type="button"
                tone="outline"
                aria-pressed={given.answer === answer}
                onClick={() => {
                  onGive({ answer });
                }}
              >
                {label}
              </Button>
            ))}
          </div>
          {given.answer === "change" ? (
            <TextArea
              aria-label={`How to change ${String(n)}`}
              ref={given.said === "" ? focusOnce : undefined}
              placeholder="How it should be instead"
              rows={3}
              className="mt-2"
              value={given.said}
              onChange={(event) => {
                onGive({ said: event.target.value });
              }}
            />
          ) : null}
        </>
      )}
    </li>
  );
}
