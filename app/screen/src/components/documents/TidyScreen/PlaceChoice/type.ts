import type { Document } from "@/lib/documents/parseDocument";
import type { TidyPlace } from "@/lib/documents/tidies";

export type PlaceChoiceProps = {
  places: TidyPlace[];
  documents: Document[];
  /** The place looked at, from 0; null when it is another card's. */
  looked: number | null;
  onLook: (place: number) => void;
  /** The places left as they are, from 1. */
  except: number[];
  /** Leaves other places as they are; undefined when that is not to be chosen. */
  onExcept?: (except: number[]) => void;
};
