import type { Reply } from "@/lib/documents/reply";

/** The page's areas reply with said as what it says of the whole page. */
export function withPageNote(current: Extract<Reply, { on: "areas" }> | undefined, page: number, said: string): Extract<Reply, { on: "areas" }> {
  return current === undefined ? { on: "areas", page, boxes: [], said, ordered: false } : { ...current, said };
}
