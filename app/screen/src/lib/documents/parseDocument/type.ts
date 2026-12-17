/** One source file the app knows, and the WORK folder its slicing lives in. */
export type Document = {
  id: number;
  name: string;
  /** Absolute path of the app's copy of the source file; empty for a document recorded before uploads. */
  file: string;
  /** Absolute path of the WORK folder. */
  work: string;
  /** The folder it is filed in on this screen; empty for none. */
  folder: string;
  /** The app keeps its own copy of the file and the WORK folder; false when both are the person's own. */
  kept: boolean;
  /** A person marked it reviewed, and has sent no comments on it since. */
  reviewed: boolean;
  /** The app has handed its work to herdr, and it is not done yet: queued, or in a pane. */
  handed: boolean;
  createdAt: Date;
};
