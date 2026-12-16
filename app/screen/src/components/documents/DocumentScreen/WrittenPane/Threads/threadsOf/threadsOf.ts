import type { Comment, Place } from "@/lib/documents/readView";

/** All that is said of one place, in the order it was said; nothing yet of one a first comment is being written on. */
export type Thread = { key: string; place: Place; comments: Comment[] };

export function placeKey({ from, to, what, quote, nth }: Place): string {
  return JSON.stringify([from, to, what, quote, nth]);
}

/** Parts comments by the place they are about, in the order the places were first spoken of, with one for the place
 * begun when nothing was said of it before. */
export function threadsOf(comments: Comment[], begun: Place | null): Thread[] {
  const threads = new Map<string, Thread>();
  for (const comment of comments) {
    const key = placeKey(comment);
    const thread = threads.get(key) ?? { key, place: comment, comments: [] };
    thread.comments.push(comment);
    threads.set(key, thread);
  }
  if (begun !== null) {
    const key = placeKey(begun);
    if (!threads.has(key)) threads.set(key, { key, place: begun, comments: [] });
  }
  return [...threads.values()];
}
