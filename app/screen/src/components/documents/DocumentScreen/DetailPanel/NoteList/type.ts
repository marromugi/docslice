import type { DraftItem } from "@/lib/documents/draftItems";

export type NoteListProps = {
  items: DraftItem[];
  /** The draft can't be changed now. */
  disabled: boolean;
  /** Takes the reply with that id out of the draft. */
  onRemove: (replyId: number) => void;
};
