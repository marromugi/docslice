import type { ReactNode } from "react";
import { Pill, type PillProps } from "@/components/ui/Pill";
import type { Comment } from "@/lib/documents/readView";
import { useReviewed } from "../../useReview";
import { Card } from "../Card";
import { Composer } from "../Composer";
import { Said } from "../Said";
import type { ThreadProps } from "./type";

const results: Record<Exclude<Comment["result"], "">, { tone: PillProps["tone"]; label: string }> = {
  done: { tone: "success", label: "Done" },
  kept: { tone: "neutral", label: "Not changed" },
  asked: { tone: "warning", label: "Question" },
};

function Turn({ who, state, children }: { who: "You" | "Claude"; state: ReactNode; children: ReactNode }) {
  return (
    <div role="listitem" className="not-first:mt-2.5 not-first:border-t not-first:border-ground not-first:pt-2.5">
      <div className="flex items-center gap-2">
        <span className="text-xs font-semibold text-muted">{who}</span>
        {state}
      </div>
      <div>{children}</div>
    </div>
  );
}

function Words({ children }: { children: string }) {
  return children === "" ? null : <p className="wrap-anywhere whitespace-pre-wrap">{children}</p>;
}

/** What was said from one comment on, by the person and by Claude, from the top down, with room to reply. */
export function Thread({ conversation }: ThreadProps) {
  const review = useReviewed();
  const { first, turns, open, draft, last } = conversation;
  const question = first.ask === 0 ? undefined : review.view?.questions.find((q) => q.id === first.ask);
  const to = open.at(-1) ?? last;
  const replying = review.writing?.was === null && turns.some(({ comment }) => comment.id === review.writing?.reply);
  return (
    <Card about={question === undefined ? first : { ...first, from: question.from, to: question.to, marks: question.marks }}>
      {/* Not an <ol>: the pane draws those as the document's own lists. */}
      <div role="list" aria-label="Thread">
        {question === undefined ? null : (
          <Turn who="Claude" state={<Pill tone={results.asked.tone}>{results.asked.label}</Pill>}>
            <Words>{question.text}</Words>
          </Turn>
        )}
        {turns.map(({ comment, answer }) => {
          if (answer && comment.result !== "") {
            const { tone, label } = results[comment.result];
            return (
              <Turn key={`answer ${String(comment.id)}`} who="Claude" state={<Pill tone={tone}>{label}</Pill>}>
                <Words>{comment.answer}</Words>
              </Turn>
            );
          }
          const state = !comment.sent ? <Pill tone="neutral">Not sent</Pill> : comment.result === "" ? <Pill tone="accent">Waiting</Pill> : null;
          return (
            <Turn key={comment.id} who="You" state={state}>
              <Said comment={comment} />
            </Turn>
          );
        })}
      </div>
      {replying ? (
        <Composer />
      ) : draft !== undefined ? null : (
        <button
          type="button"
          onClick={() => {
            review.answer({ reply: to });
          }}
          className="mt-2.5 w-full rounded-md bg-ground px-2.5 py-1.5 text-left text-faint hover:text-muted"
        >
          {open.length > 0 ? "Answer…" : "Reply…"}
        </button>
      )}
    </Card>
  );
}
