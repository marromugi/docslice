import type { Reply } from "@/lib/documents/reply";

/** One answer a person can give to a doubt. */
export type DoubtAnswer = { key: string; label: string; reply: Reply };

/** The answers offered as buttons, and the kinds an area can be made, offered in a list. */
export type DoubtAnswers = { buttons: DoubtAnswer[]; kinds: DoubtAnswer[] };
