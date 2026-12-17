import type { Comment } from "@/lib/documents/readView";

/** One thing said: what the person wrote in comment, or what was answered to it. */
export type Turn = { comment: Comment; answer: boolean };

/** A comment sent and all that was said from it on. */
export type Conversation = {
  first: Comment;
  /** In the order they were said. */
  turns: Turn[];
  /** The comments asked back on with nothing sent since. */
  open: Comment[];
  /** The reply kept and not sent. */
  draft: Comment | undefined;
  /** The last comment sent. */
  last: Comment;
};

/** The number of the last comment sent when the turn was said. Comments are numbered in the order they are sent. */
function at({ comment, answer }: Turn): number {
  return answer ? Math.max(comment.id, comment.after) : comment.id;
}

function conversationOf(first: Comment, comments: Comment[]): Conversation {
  const turns = comments
    .flatMap((comment): Turn[] => (comment.result === "" ? [{ comment, answer: false }] : [{ comment, answer: false }, { comment, answer: true }]))
    .sort((a, b) => at(a) - at(b) || Number(a.answer) - Number(b.answer));
  const last = comments.findLast((c) => c.sent) ?? first;
  const since = turns.findIndex((t) => !t.answer && t.comment === last);
  return {
    first,
    turns,
    open: turns.slice(since).flatMap((t) => (t.answer && t.comment.result === "asked" ? [t.comment] : [])),
    draft: comments.find((c) => !c.sent),
    last,
  };
}

/** Parts the comments sent, and the replies to them, by the first one each goes back to, in the order those were made. */
export function conversationsOf(comments: Comment[]): Conversation[] {
  const of = new Map<number, Comment[]>();
  const all: Comment[][] = [];
  for (const comment of comments) {
    const before = comment.reply === 0 ? undefined : of.get(comment.reply);
    if (before === undefined && !comment.sent) continue;
    const thread = before ?? [];
    if (before === undefined) all.push(thread);
    thread.push(comment);
    of.set(comment.id, thread);
  }
  return all.flatMap((thread) => (thread[0] === undefined ? [] : [conversationOf(thread[0], thread)]));
}
