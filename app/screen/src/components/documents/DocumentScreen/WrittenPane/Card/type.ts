import type { ReactNode } from "react";
import type { Place } from "@/lib/documents/readView";

export type CardProps = {
  /** The place: lines of the document as they are, or, for what was sent, marks of the file. */
  about: Place & { marks: string[]; sent: boolean };
  children: ReactNode;
};
