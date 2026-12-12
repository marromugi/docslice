import type { Doubt } from "@/lib/documents/readPage";

export type DoubtCardProps = {
  doubt: Doubt;
  onSelectArea: (area: number) => void;
};
