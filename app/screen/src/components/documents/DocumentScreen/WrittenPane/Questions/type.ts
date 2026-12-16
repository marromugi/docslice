import type { Comment } from "@/lib/documents/readView";

export type AnswerProps = {
  /** The answer kept and not sent. */
  written: Comment | undefined;
  /** An answer is being written. */
  writing: boolean;
  options: string[];
  onChoose: (option: string) => void;
  onAnswer: () => void;
};
