import { isRecord } from "@/lib/documents/isRecord";
import { isWholeNumber } from "@/lib/documents/isWholeNumber";
import { writeJson, type Written } from "@/lib/documents/writeJson";

/** Sends every comment not sent of the document with id, and returns how many there were. */
export function sendComments(id: number): Promise<Written<number>> {
  return writeJson(`api/documents/${String(id)}/send`, "POST", undefined, (body) => (isRecord(body) && isWholeNumber(body.sent, 0) ? body.sent : undefined));
}
