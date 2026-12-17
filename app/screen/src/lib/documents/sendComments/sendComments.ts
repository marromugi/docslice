import { isRecord } from "@/lib/documents/isRecord";
import { isWholeNumber } from "@/lib/documents/isWholeNumber";
import { writeJson, type Written } from "@/lib/documents/writeJson";

/** How many comments were sent, and whether the app queued their answering for herdr. */
export type Sent = { sent: number; queued: boolean };

/** Sends every comment not sent of the document with id, and returns how many there were. */
export function sendComments(id: number): Promise<Written<Sent>> {
  return writeJson(`api/documents/${String(id)}/send`, "POST", undefined, (body) =>
    isRecord(body) && isWholeNumber(body.sent, 0) && typeof body.queued === "boolean" ? { sent: body.sent, queued: body.queued } : undefined,
  );
}
