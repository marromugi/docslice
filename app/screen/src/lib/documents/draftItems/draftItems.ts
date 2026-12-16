import { boxLetter } from "@/lib/documents/boxLetter";
import { linesName } from "@/lib/documents/linesName";
import type { KeptReply } from "@/lib/documents/readFeedback";
import type { Reply, WordsLines } from "@/lib/documents/reply";
import type { DraftItem } from "./type";

/** The most characters of page.md's lines a comment on them is shown after. */
const quoted = 40;

/** The boxes of a page's words, as a person reads them after the page; "" when there are none. */
function boxesNamed({ boxes }: Reply): string {
  if (boxes.length === 0) return "";
  return ` · ${boxes.length === 1 ? "box" : "boxes"} ${boxes.map((_, i) => boxLetter(i)).join(", ")}`;
}

/** The start of the lines a comment is on: the first that holds anything. */
function quote({ text }: WordsLines): string {
  const first = (text.split("\n").find((line) => line.trim() !== "") ?? "").trim();
  const start = Array.from(first).slice(0, quoted).join("");
  return start === first ? first : `${start}…`;
}

/** A page's words, then each comment on its lines after the lines, then each box's after its letter, a line each. */
function wordsOf({ said, lines, boxes }: Reply): string {
  const all = [
    said,
    ...lines.map((piece) => `${linesName(piece)} “${quote(piece)}”: ${piece.said}`),
    ...boxes.map((box, i) => (box.said === "" ? "" : `${boxLetter(i)}: ${box.said}`)),
  ].filter((line) => line !== "");
  return all.length === 0 ? "No words yet: write what to improve over the page." : all.join("\n");
}

/** Everything the draft holds, one item per page: what to improve of it, of lines of its page.md and of its boxes. */
export function draftItems(replies: readonly KeptReply[]): DraftItem[] {
  return replies.map(({ id, reply }) => ({ id, where: `p${String(reply.page)}${boxesNamed(reply)}`, text: wordsOf(reply) }));
}
