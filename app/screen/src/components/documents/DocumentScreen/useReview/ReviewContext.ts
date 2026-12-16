import { createContext, useContext } from "react";
import type { Review } from "./type";

export const ReviewContext = createContext<Review | null>(null);

/** The review of the page shown, for the parts of its document. */
export function useReviewed(): Review {
  const review = useContext(ReviewContext);
  if (review === null) throw new Error("this part of a document is drawn outside a ReviewContext");
  return review;
}
