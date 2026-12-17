import { Note } from "@/components/ui/Note";
import { conversationsOf } from "@/lib/documents/conversations";
import type { View } from "@/lib/documents/readView";
import { useReviewed } from "../../useReview";
import { Questions } from "../Questions";
import { Sent } from "../Sent";
import { Threads } from "../Threads";
import { threadsOf } from "../Threads/threadsOf";

const everyLine = Number.MAX_SAFE_INTEGER;

/** How many places are spoken of and not sent yet, and how many questions wait for an answer. */
export function countOf(view: View): number {
  const unsent = threadsOf(
    view.comments.filter((c) => !c.sent && c.reply === 0 && c.ask === 0),
    null,
  ).length;
  const back = conversationsOf(view.comments).filter(({ open }) => open.length > 0).length;
  const asked = view.questions.filter((q) => !view.comments.some((c) => c.sent && c.ask === q.id)).length;
  return unsent + back + asked;
}

/** All that is said of the page in one list: the agent's questions, the comments not sent yet, and what was sent before. */
export function Comments() {
  const { view, writing } = useReviewed();
  if (view == null) return null;
  return (
    <>
      {countOf(view) === 0 && writing === null ? <Note className="mb-6">Nothing is said of this page yet.</Note> : null}
      <Questions />
      <Threads from={0} to={everyLine} />
      <Threads from={0} to={everyLine} footnote />
      <Sent />
    </>
  );
}
