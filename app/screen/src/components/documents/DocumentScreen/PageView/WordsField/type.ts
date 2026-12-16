import type { UseWrittenWords } from "@/hooks/documents/useWrittenWords";

export type WordsFieldProps = {
  /** What the words are on, as the field is called. */
  name: string;
  placeholder: string;
  words: Omit<UseWrittenWords, "addsOnLeaving">;
  /** The draft can't be changed now. */
  disabled: boolean;
  /** The field takes the focus as it first shows. */
  autoFocus?: boolean;
  /** The person goes to the field, or leaves it. */
  onFocus?: () => void;
  onBlur?: () => void;
  /** The person is done here, as Escape says; the key is left alone without it. */
  onEscape?: () => void;
};
