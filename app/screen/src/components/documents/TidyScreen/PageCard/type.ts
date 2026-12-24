import type { TidyPage } from "@/lib/documents/tidies";
import type { Given } from "../useAnswers";

export type PageCardProps = {
  page: TidyPage;
  /** The document's name. */
  name: string;
  given: Given;
  /** Changes the answer; undefined once it was sent. */
  onGive?: (change: Partial<Given>) => void;
  shown: boolean;
  /** The place looked at, from 0; null for the whole page. */
  look: number | null;
  onLook: (look: number | null) => void;
};
