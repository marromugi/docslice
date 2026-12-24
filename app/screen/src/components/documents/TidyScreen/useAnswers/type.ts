import type { TidyAnswer, TidyPlace } from "@/lib/documents/tidies";

/** An answer as far as it is given. */
export type Given = Omit<TidyAnswer, "answer" | "n"> & { answer: TidyAnswer["answer"] | null };

/** A change of the person's own as far as it is written; key tells it from the others. */
export type OwnGiven = { key: number; said: string; place: TidyPlace };

export type Answers = {
  of: (n: number) => Given;
  give: (n: number, change: Partial<Given>) => void;
  own: OwnGiven[];
  add: (place: TidyPlace) => void;
  write: (key: number, said: string) => void;
  remove: (key: number) => void;
  /** How many have no answer yet, or one that says too little to be sent. */
  left: number;
  /** The documents a change is taken to that are no longer marked reviewed: nothing can be sent while there are any. */
  unreviewed: string[];
  /** Takes every proposal that has no answer yet. */
  makeRest: () => void;
  sending: boolean;
  problem: string | null;
  send: () => void;
};
