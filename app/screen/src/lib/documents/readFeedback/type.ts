import type { Reply } from "@/lib/documents/reply";

/** One send of the draft into WORK, and the line to paste into Claude Code to take it in. */
export type Send = { n: number; at: string; file: string; line: string };

/** A reply the app keeps for the document: in the draft while `sent` is null. */
export type KeptReply = {
  id: number;
  target: string;
  reply: Reply;
  updatedAt: string;
  sent: { n: number; at: string } | null;
};

/** Every reply of the document, in the order each target was first put, and its sends, oldest first. */
export type Feedback = { replies: KeptReply[]; sends: Send[] };
