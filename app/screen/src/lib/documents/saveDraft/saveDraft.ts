import { isRecord } from "@/lib/documents/isRecord";
import { type KeptReply, parseKeptReply } from "@/lib/documents/readFeedback";
import type { Reply } from "@/lib/documents/reply";
import { type Written, writeJson } from "@/lib/documents/writeJson";

/** Puts reply in the draft of the document with id, in place of the draft's reply on the same page if there is one. */
export function saveDraft(id: number, reply: Reply): Promise<Written<KeptReply>> {
  return writeJson(`api/documents/${String(id)}/feedback`, "POST", reply, (answer) => (isRecord(answer) ? parseKeptReply(answer.reply) : undefined));
}
