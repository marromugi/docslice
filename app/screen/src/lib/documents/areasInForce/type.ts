import type { KeptReply } from "@/lib/documents/readFeedback";
import type { AreasReply } from "@/lib/documents/reply";

export type KeptAreas = KeptReply & { reply: AreasReply };

export type AreasInForce = {
  /** The draft's areas reply on the page. */
  draft: KeptAreas | undefined;
  /** The last one sent, which the CLI keeps of the page; undefined when that one took everything back. */
  sent: KeptAreas | undefined;
  /** Every box and word still wanted on the page: the draft's, else the last sent. */
  wanted: AreasReply | undefined;
};
