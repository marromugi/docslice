import type { At } from "@/lib/documents/reply";

/** A line from a box to what it is linked to, between their centres in fractions of the picture. */
export type Link = {
  /** The linked box, by its place in the page's areas reply. */
  index: number;
  letter: string;
  kind: string;
  as: "on" | "refer";
  /** What it is linked to, as people read it: "Box A" or "Area 3". */
  to: string;
  from: [x: number, y: number];
  end: [x: number, y: number];
};

/** A box as the picture shows it now: where it is being moved to, or where the draft has it. */
export type Placed = { index: number; letter: string; kind: string; said: string; at: At; as?: "on" | "refer"; to?: string | number };
