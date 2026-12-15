import type { DraftItem, DraftRemoval } from "@/lib/documents/draftItems";

export type NoteListProps = {
  items: DraftItem[];
  /** What was sent and still stands, which the draft doesn't repeat. */
  sent: DraftItem[];
  /** The draft can't be changed now. */
  disabled: boolean;
  onRemove: (removal: DraftRemoval) => void;
};
