import type { ReadFailure } from "@/lib/documents/getJson";

export type UsePolled<T> = {
  /** The last value read; undefined until there is one. */
  value: T | undefined;
  /** Why the last read failed; null when it didn't. */
  failure: ReadFailure | null;
  /** Takes value as the one read, such as the app's answer to a change of it. */
  change: (value: T) => void;
};
