import type { KeptReply, Send } from "@/lib/documents/readFeedback";

/** A send, and the replies it wrote. */
export type Sent = { send: Send; replies: KeptReply[] };
