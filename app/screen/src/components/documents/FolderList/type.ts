import type { FolderGroup } from "@/lib/documents/groupByFolder";

export type FolderListProps = {
  /** The named folders, in the order to show. */
  folders: FolderGroup[];
};
