import type { Area } from "@/lib/documents/readPage";

export type AreaKindProps = {
  /** The selected area. */
  area: Area;
  /** The page's areas. */
  areas: readonly Area[];
  /** The kind the draft or last send gives it; its own when nothing does. */
  kind: string;
  /** The draft can't be changed now. */
  disabled: boolean;
  onKind: (kind: string) => void;
};
