import type { TidyAnswer } from "@/lib/documents/tidies";

/** An answer as far as it is given. */
export type Given = { answer: TidyAnswer["answer"] | null; said: string };

export type Answers = {
  of: (n: number) => Given;
  give: (n: number, change: Partial<Given>) => void;
  /** How many have no answer yet, or one that says too little to be sent. */
  left: number;
  /** The documents to change that are no longer marked reviewed: nothing can be sent while there are any. */
  unreviewed: string[];
  /** Keeps every page that has no answer yet. */
  keepRest: () => void;
  sending: boolean;
  problem: string | null;
  send: () => void;
};
