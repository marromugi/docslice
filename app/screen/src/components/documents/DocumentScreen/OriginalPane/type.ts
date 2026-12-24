import type { Light } from "../useReview/type";

export type OriginalPaneProps = {
  /** The page's number, from 1. */
  page: number;
  title: string;
  /** The URL of its picture. */
  picture: string;
  /** Its width over its height. */
  ratio: number;
  /** Where in it to look. */
  light: Light;
};
