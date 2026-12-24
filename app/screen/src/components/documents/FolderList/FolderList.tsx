import { clsx } from "clsx";
import { TidyStanding } from "@/components/documents/TidyStanding";
import { FileIcon } from "@/components/ui/FileIcon";
import { useRoute } from "@/hooks/common/useRoute";
import { tidyOfFolder, waitingIn } from "@/lib/documents/tidyOf";
import type { FolderListProps } from "./type";

/** One row per folder: a link that opens it, how many documents it holds and how many are reviewed, and its tidying. */
export function FolderList({ folders, tidies }: FolderListProps) {
  const { link } = useRoute();
  return (
    <ul aria-label="Folders" className="border-t border-line">
      {folders.map((g) => {
        const reviewed = g.documents.filter((d) => d.reviewed).length;
        return (
          <li
            key={g.folder}
            className={clsx(
              // layout
              "flex flex-wrap items-center gap-x-4 gap-y-1.5",
              // shape
              "border-b border-line px-3 py-2",
            )}
          >
            <a {...link({ screen: "folder", folder: g.folder })} className="flex min-w-40 flex-1 items-center gap-2 hover:underline">
              <FileIcon shape="folder" aria-label="Folder" />
              <span className="min-w-0 truncate text-accent">{g.folder}</span>
              <span className="text-xs text-muted">{g.documents.length}</span>
            </a>
            <span className="text-xs text-muted tabular-nums">
              {reviewed} of {g.documents.length} reviewed
            </span>
            {tidies === undefined ? null : (
              <TidyStanding
                tidy={tidyOfFolder(tidies, g.folder)}
                target={g.folder}
                of={{ folder: g.folder }}
                name={g.folder}
                start={`Tidy ${String(reviewed)} reviewed`}
                drops={waitingIn(tidies, g.documents.map((d) => d.id))}
                why={reviewed === 0 ? "Mark a document reviewed first" : null}
              />
            )}
          </li>
        );
      })}
    </ul>
  );
}
