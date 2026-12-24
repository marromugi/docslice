import type { Document } from "@/lib/documents/parseDocument";
import type { Proposal } from "@/lib/documents/tidies";
import type { Given } from "../useAnswers";

export type ProposalCardProps = {
  proposal: Proposal;
  documents: Document[];
  given: Given;
  /** Changes the answer; undefined once it was sent. */
  onGive?: (change: Partial<Given>) => void;
  looked: number | null;
  onLook: (place: number) => void;
};
