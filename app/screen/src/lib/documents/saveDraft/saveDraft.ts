import { isRecord } from "@/lib/documents/isRecord";
import { type KeptReply, parseKeptReply } from "@/lib/documents/readFeedback";
import { type Reply, replyBody } from "@/lib/documents/reply";
import { type Written, writeJson } from "@/lib/documents/writeJson";

/** Puts reply in the draft of the document with id, in place of the draft's reply on the same target if there is one. */
export function saveDraft(id: number, reply: Reply): Promise<Written<KeptReply>> {
  return writeJson(`api/documents/${String(id)}/feedback`, "POST", replyBody(reply), (answer) => (isRecord(answer) ? parseKeptReply(answer.reply) : undefined));
}
