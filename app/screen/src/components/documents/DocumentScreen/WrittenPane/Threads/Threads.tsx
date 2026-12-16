import { useReviewed } from "../../useReview";
import { Card } from "../Card";
import { Composer } from "../Composer";
import { Said } from "../Said";
import { placeKey, threadsOf } from "./threadsOf";
import type { ThreadsProps } from "./type";

/** What the person says, not sent yet, of the places whose last line is in lines from to to: a card for each place,
 * with room to say more. What is said of a footnote goes under the footnote. */
export function Threads({ from, to, footnote = false }: ThreadsProps) {
  const review = useReviewed();
  const { view, writing } = review;
  if (view == null) return null;
  const begun = writing !== null && writing.was === null && writing.reply === 0 && writing.ask === 0 ? writing.place : null;
  const threads = threadsOf(
    view.comments.filter((c) => !c.sent && c.reply === 0 && c.ask === 0),
    begun,
  ).filter(({ place }) => place.to >= from && place.to <= to && footnote === view.notes.some((note) => note.line === place.to));
  return threads.map(({ key, place, comments }) => (
    <Card key={key} about={{ ...place, marks: [], sent: false }}>
      {comments.map((comment) => (
        <Said key={comment.id} comment={comment} />
      ))}
      {begun !== null && placeKey(begun) === key ? (
        <Composer />
      ) : (
        <button
          type="button"
          onClick={() => {
            review.write(place);
          }}
          className="mt-1.5 w-full rounded-md bg-ground px-2.5 py-1.5 text-left text-faint hover:text-muted"
        >
          Add a comment…
        </button>
      )}
    </Card>
  ));
}
