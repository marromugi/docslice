import type { ReadFailure } from "@/lib/documents/getJson";

/** Where the writing of a document stands. `none`: its file has not been opened yet. `older`: only what a version of
 * docslice before this screen left is there. */
export type Progress = {
  state: "none" | "older" | "writing" | "written";
  /** How many pages the file has, and how many of them are written. */
  pages: number;
  written: number;
  /** Comments the person has not sent. */
  drafts: number;
  /** Comments sent that nothing was done about yet. */
  waiting: number;
  /** Questions the person has sent no answer to. */
  questions: number;
  /** Its slicing is handed to herdr and not done yet. */
  handed: boolean;
};

/** Why a document's progress couldn't be had. `missing`: the app holds no such document. */
export type ProgressFailure = ReadFailure;
