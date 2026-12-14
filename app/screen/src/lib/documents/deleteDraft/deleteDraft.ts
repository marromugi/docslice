import { type Written, writeJson } from "@/lib/documents/writeJson";

/** Takes the reply with replyId out of the draft of the document with id. */
export function deleteDraft(id: number, replyId: number): Promise<Written<null>> {
  return writeJson(`api/documents/${String(id)}/feedback/${String(replyId)}`, "DELETE", undefined, (answer) => (answer === null ? null : undefined));
}
