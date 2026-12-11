/** One source file the app knows, and the WORK folder its slicing lives in. */
export type Document = {
  id: number;
  name: string;
  /** Absolute path of the WORK folder. */
  work: string;
  createdAt: Date;
};
