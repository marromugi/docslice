import type { UseWrittenWords } from "@/hooks/documents/useWrittenWords";

export type PageWordsProps = {
  words: UseWrittenWords;
  /** The draft can't be changed now. */
  disabled: boolean;
};
