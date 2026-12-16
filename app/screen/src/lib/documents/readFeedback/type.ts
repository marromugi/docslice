import type { Reply } from "@/lib/documents/reply";

/** One send of the draft into WORK, and the line to paste into Claude Code to take it in. */
export type Send = { n: number; at: string; file: string; line: string };

/** A reply in the document's draft, or one a send took out of it. */
export type KeptReply = {
  id: number;
  target: string;
  reply: Reply;
  updatedAt: string;
};

/** The draft's replies, in the order each target was first put, and the document's sends, oldest first. */
export type Feedback = { replies: KeptReply[]; sends: Send[] };
