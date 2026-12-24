import { clsx } from "clsx";
import { Button } from "@/components/ui/Button";
import { Pill } from "@/components/ui/Pill";
import { TextArea } from "@/components/ui/TextArea";
import type { PageCardProps } from "./type";

const answers = [
  { answer: "keep", label: "Keep" },
  { answer: "back", label: "Put back" },
  { answer: "change", label: "Change…" },
] as const;

/** Moves to a box the person just asked for. */
function focusOnce(box: HTMLTextAreaElement | null) {
  box?.focus();
}

/** One page the clean copy changed: what changed, where to look, and the person's answer; once sent, what became of it. */
export function PageCard({ page, name, given, onGive, shown, look, onLook }: PageCardProps) {
  const at = shown ? look : null;
  const title = `${name} p. ${String(page.page)}`;
  return (
    <li
      aria-label={title}
      className={clsx(
        // relative holds what is hidden from sight but read aloud: placed by the page, it would make the page itself scroll
        "relative rounded-lg border bg-white px-3.5 py-3 text-[13px]",
        shown ? "border-accent ring-1 ring-accent" : "border-line",
      )}
    >
      <button
        type="button"
        aria-pressed={shown}
        className="block w-full text-left"
        onClick={() => {
          onLook(null);
        }}
      >
        <span className="block text-sm font-semibold wrap-anywhere">{title}</span>
        <span className="mt-1 block wrap-anywhere text-muted">{page.what}</span>
      </button>
      {page.look.length === 0 ? null : (
        <ul aria-label="Where to look" className="mt-2 flex flex-col gap-1.5">
          {page.look.map(({ words, said }, i) => (
            <li key={`${said} ${words.join(" ")}`}>
              <button
                type="button"
                aria-pressed={at === i}
                className={clsx("w-full rounded-[5px] px-2 py-1 text-left text-xs", "bg-warning-ground text-warning", at === i && "ring-1 ring-warning")}
                onClick={() => {
                  onLook(i);
                }}
              >
                {said}
              </button>
            </li>
          ))}
        </ul>
      )}
      {page.compared.length === 0 ? null : (
        <details className="mt-2 text-xs">
          <summary className="cursor-pointer font-medium text-warning">Words differ from before ({page.compared.length})</summary>
          <ul className="mt-1 list-disc pl-4 wrap-anywhere">
            {page.compared.map((line) => (
              <li key={line}>{line}</li>
            ))}
          </ul>
        </details>
      )}
      {onGive === undefined ? (
        <div className="mt-2.5 flex flex-wrap items-center gap-2">
          {given.answer === null ? <Pill>Not reviewed</Pill> : null}
          {given.answer === "keep" ? <Pill tone="success">Kept</Pill> : null}
          {given.answer === "back" ? <Pill>Put back</Pill> : null}
          {given.answer === "change" ? page.result === "" ? <Pill tone="accent">Not changed yet</Pill> : page.result === "made" ? <Pill tone="success">Changed</Pill> : <Pill tone="warning">Not changed</Pill> : null}
          {given.said === "" ? null : <p className="w-full">{given.said}</p>}
          {page.said === "" ? null : <p className="w-full text-muted">{page.said}</p>}
        </div>
      ) : (
        <>
          <div role="group" aria-label={`Answer to ${title}`} className="mt-2.5 flex flex-wrap gap-1.5">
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
              aria-label={`How to change ${title}`}
              ref={given.said === "" ? focusOnce : undefined}
              placeholder="What to change on this page"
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
