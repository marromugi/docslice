import type { AreasReply } from "@/lib/documents/reply";

/** The page's areas reply with said as what a person wrote of the whole page, its boxes left as they are. */
export function withPageWords(current: AreasReply | undefined, page: number, said: string): AreasReply {
  return { on: "areas", page, boxes: current?.boxes ?? [], said, ordered: current?.ordered ?? false };
}
