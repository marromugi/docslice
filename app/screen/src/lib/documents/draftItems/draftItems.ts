import { answerLabel } from "@/lib/documents/answerLabel";
import { boxLetter } from "@/lib/documents/boxLetter";
import type { KeptReply } from "@/lib/documents/readFeedback";
import type { WordsReply } from "@/lib/documents/reply";
import type { DraftItem } from "./type";

/** The boxes of a page's words, as a person reads them after the page; "" when there are none. */
function boxesNamed({ boxes }: WordsReply): string {
  if (boxes.length === 0) return "";
  return ` · ${boxes.length === 1 ? "box" : "boxes"} ${boxes.map((_, i) => boxLetter(i)).join(", ")}`;
}

/** A page's words, then each box's comment after its letter, a line each. */
function wordsOf({ said, boxes }: WordsReply): string {
  const lines = [said, ...boxes.map((box, i) => (box.said === "" ? "" : `${boxLetter(i)}: ${box.said}`))].filter((line) => line !== "");
  return lines.length === 0 ? "No words yet: write what to improve over the page." : lines.join("\n");
}

/** Everything the draft holds, one item per reply: an answer, a note beside a doubt, or what to improve of a page and
 * of its boxes. */
export function draftItems(replies: readonly KeptReply[]): DraftItem[] {
  return replies.map(({ id, reply }) => {
    const page = `p${String(reply.page)}`;
    switch (reply.on) {
      case "answer":
        return { id, where: `${page} · doubt ${reply.id}`, text: answerLabel(reply) };
      case "said":
        return { id, where: `${page} · doubt ${reply.id}`, text: reply.said };
      case "words":
        return { id, where: `${page}${boxesNamed(reply)}`, text: wordsOf(reply) };
      default: {
        const unknown: never = reply;
        throw new Error(`no item for reply ${JSON.stringify(unknown)}`);
      }
    }
  });
}
