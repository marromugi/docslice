import { useReviewed } from "../../useReview";
import { Card } from "../Card";
import { Said } from "../Said";

/** What was sent before and what was done about it, the last first. */
export function Sent() {
  const { view } = useReviewed();
  if (view == null) return null;
  const { comments, questions } = view;
  const replyTo = (id: number) => comments.find((c) => c.sent && c.reply === id);
  // One asked back and not answered is among the questions.
  const past = comments.filter((c) => c.sent && c.reply === 0 && (c.result !== "asked" || replyTo(c.id) !== undefined)).reverse();
  if (past.length === 0) return null;
  return (
    <section data-added className="mt-8 border-t border-line pt-4">
      <h2 className="mb-3 text-[15px] font-semibold">Sent before</h2>
      {past.map((comment) => {
        const question = questions.find((q) => q.id === comment.ask);
        const reply = replyTo(comment.id);
        return (
          <Card key={comment.id} about={question === undefined ? comment : { ...comment, from: question.from, to: question.to, marks: question.marks }}>
            {question === undefined ? null : <p className="wrap-anywhere whitespace-pre-wrap text-muted">{question.text}</p>}
            <Said comment={comment} />
            {reply === undefined ? null : <Said comment={reply} />}
          </Card>
        );
      })}
    </section>
  );
}
