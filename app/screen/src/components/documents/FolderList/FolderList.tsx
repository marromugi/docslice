import { clsx } from "clsx";
import { FileIcon } from "@/components/ui/FileIcon";
import { useRoute } from "@/hooks/common/useRoute";
import type { FolderListProps } from "./type";

/** One row per folder: a link that opens it, and how many documents it holds. */
export function FolderList({ folders }: FolderListProps) {
  const { link } = useRoute();
  return (
    <ul
      aria-label="Folders"
      className={clsx(
        // layout
        "grid grid-cols-[repeat(auto-fill,minmax(14rem,1fr))] gap-2",
      )}
    >
      {folders.map((g) => (
        <li key={g.folder}>
          <a
            {...link({ screen: "folder", folder: g.folder })}
            className={clsx(
              // layout
              "flex items-center gap-2",
              // shape
              "rounded-md border border-line px-3 py-2",
              // color
              "hover:bg-ground",
            )}
          >
            <FileIcon shape="folder" aria-label="Folder" />
            <span className="min-w-0 flex-1 truncate text-accent">{g.folder}</span>
            <span className="text-xs text-muted">{g.documents.length}</span>
          </a>
        </li>
      ))}
    </ul>
  );
}
