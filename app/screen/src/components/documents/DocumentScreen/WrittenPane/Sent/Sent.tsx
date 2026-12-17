import { conversationsOf } from "@/lib/documents/conversations";
import { useReviewed } from "../../useReview";
import { Thread } from "../Thread";

/** What was sent before and what came of it, the thread last written in first. */
export function Sent() {
  const { view } = useReviewed();
  if (view == null) return null;
  // One with a question open is among the questions.
  const past = conversationsOf(view.comments)
    .filter(({ open }) => open.length === 0)
    .sort((a, b) => b.last.id - a.last.id);
  if (past.length === 0) return null;
  return (
    <section data-added className="mt-8 border-t border-line pt-4">
      <h2 className="mb-3 text-[15px] font-semibold">Sent before</h2>
      {past.map((conversation) => (
        <Thread key={conversation.first.id} conversation={conversation} />
      ))}
    </section>
  );
}
