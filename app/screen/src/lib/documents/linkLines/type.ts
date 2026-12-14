import type { At } from "@/lib/documents/reply";
import type { Target } from "@/lib/documents/targetAt";

/** A line from a box to what it is linked to, between their centres in fractions of the picture. */
export type Link = {
  /** The linked box, by its place in the page's areas reply. */
  index: number;
  letter: string;
  kind: string;
  as: "on" | "refer";
  /** What it is linked to, as people read it: "Box A", "Area 3", or "Area 3 as title" for a box that gives the area that kind. */
  to: string;
  from: [x: number, y: number];
  end: [x: number, y: number];
};

/** A link being dragged out of a box: from its centre to the pointer, and what it would go to there. */
export type Linking = { from: [x: number, y: number]; end: [x: number, y: number]; target: Target | null };

/** A box as the picture shows it now: where it is being moved to, or where the draft has it. */
export type Placed = { index: number; letter: string; kind: string; said: string; at: At; as?: "on" | "refer"; to?: string | number };
