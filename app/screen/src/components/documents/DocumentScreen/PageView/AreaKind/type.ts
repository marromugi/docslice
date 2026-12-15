import type { Area } from "@/lib/documents/readPage";

export type AreaKindProps = {
  /** The selected area. */
  area: Area;
  /** The kind the draft or last send gives it; its own when nothing does. */
  kind: string;
  /** Another area is at its very place, so no kind can be given it here. */
  shared: boolean;
  /** The draft can't be changed now. */
  disabled: boolean;
  onKind: (kind: string) => void;
};
