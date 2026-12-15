import { isRecord } from "@/lib/documents/isRecord";
import { parseList } from "@/lib/documents/parseList";
import { parseKeptReply, parseSend } from "@/lib/documents/readFeedback";
import { type Written, writeJson } from "@/lib/documents/writeJson";
import type { Sent } from "./type";

function parseSent(answer: unknown): Sent | undefined {
  if (!isRecord(answer)) return undefined;
  const send = parseSend(answer.send);
  const replies = parseList(answer.replies, parseKeptReply);
  return send === undefined || replies === undefined ? undefined : { send, replies };
}

/** Writes the draft of the document with id into its WORK folder, for `docslice answer --from` to take in. */
export function sendFeedback(id: number): Promise<Written<Sent>> {
  return writeJson(`api/documents/${String(id)}/feedback/send`, "POST", undefined, parseSent);
}
