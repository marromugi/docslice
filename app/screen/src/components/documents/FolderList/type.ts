import type { FolderGroup } from "@/lib/documents/groupByFolder";
import type { Tidy } from "@/lib/documents/tidies";

export type FolderListProps = {
  /** The named folders, in the order to show. */
  folders: FolderGroup[];
  /** Every tidying, the one started last first; undefined until they are read. */
  tidies: Tidy[] | undefined;
};
