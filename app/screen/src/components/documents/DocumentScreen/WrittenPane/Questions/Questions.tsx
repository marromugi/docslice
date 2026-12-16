import { Button } from "@/components/ui/Button";
import type { Comment } from "@/lib/documents/readView";
import { useReviewed } from "../../useReview";
import { Card } from "../Card";
import { Composer } from "../Composer";
import { Said } from "../Said";
import type { AnswerProps } from "./type";

/** The answer being written, the one written, or ways to answer. */
function Answer({ written, writing, options, onAnswer, onChoose }: AnswerProps) {
  if (written !== undefined) return <Said comment={written} />;
  if (writing) return <Composer />;
  return (
    <div className="mt-2 flex flex-wrap gap-2">
      {options.map((option) => (
        <Button
          key={option}
          type="button"
          tone="outline"
          onClick={() => {
            onChoose(option);
          }}
        >
          {option}
        </Button>
      ))}
      <Button type="button" tone="outline" onClick={onAnswer}>
        {options.length > 0 ? "Something else…" : "Answer…"}
      </Button>
    </div>
  );
}

/** What the agent asks the person, on its own or back on a comment, until an answer is sent. */
export function Questions() {
  const review = useReviewed();
  const { view, writing } = review;
  if (view == null) return null;
  const { comments } = view;
  const answered = (is: (c: Comment) => boolean) => comments.some((c) => c.sent && is(c));
  const back = comments.filter((c) => c.result === "asked" && !answered((a) => a.reply === c.id));
  const asked = view.questions.filter((q) => !answered((a) => a.ask === q.id));
  if (back.length + asked.length === 0) return null;
  return (
    <section data-added className="mb-6">
      <h2 className="mb-3 text-[15px] font-semibold">Questions for you</h2>
      {back.map((comment) => (
        <Card key={`reply ${String(comment.id)}`} about={comment}>
          <Said comment={comment} />
          <Answer
            written={comments.find((c) => !c.sent && c.reply === comment.id)}
            writing={writing?.reply === comment.id}
            options={[]}
            onChoose={() => undefined}
            onAnswer={() => {
              review.answer({ reply: comment });
            }}
          />
        </Card>
      ))}
      {asked.map((question) => (
        <Card key={`ask ${String(question.id)}`} about={{ ...question, what: "", quote: "", nth: 0, sent: true }}>
          <p className="wrap-anywhere whitespace-pre-wrap">{question.text}</p>
          <Answer
            written={comments.find((c) => !c.sent && c.ask === question.id)}
            writing={writing?.ask === question.id}
            options={question.options}
            onChoose={(option) => {
              review.choose(question, option);
            }}
            onAnswer={() => {
              review.answer({ ask: question });
            }}
          />
        </Card>
      ))}
    </section>
  );
}
