/** One source file the app knows, and the WORK folder its slicing lives in. */
export type Document = {
  id: number;
  name: string;
  /** Absolute path of the WORK folder. */
  work: string;
  createdAt: Date;
};

/** Why the document list couldn't be had. */
export type ListFailure = "unreachable" | "refused" | "server" | "malformed";

export type ListResult = { ok: true; documents: Document[] } | { ok: false; failure: ListFailure };
