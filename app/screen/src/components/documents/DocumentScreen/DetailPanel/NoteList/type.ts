import type { DraftItem, DraftRemoval } from "@/lib/documents/draftItems";

export type NoteListProps = {
  items: DraftItem[];
  /** The draft can't be changed now. */
  disabled: boolean;
  onRemove: (removal: DraftRemoval) => void;
};
