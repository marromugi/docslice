import type { DrawnBox, Reply } from "@/lib/documents/reply";

/** The page's areas reply with a box a person drew put after its other boxes, so no letter already given changes. The
 * CLI keeps one areas reply per page, so drawn boxes go in the one that holds the notes on the page's areas. */
export function withDrawnBox(current: Extract<Reply, { on: "areas" }> | undefined, page: number, box: DrawnBox): Extract<Reply, { on: "areas" }> {
  if (current === undefined) return { on: "areas", page, boxes: [box], said: "", ordered: false };
  return { ...current, boxes: [...current.boxes, box] };
}
