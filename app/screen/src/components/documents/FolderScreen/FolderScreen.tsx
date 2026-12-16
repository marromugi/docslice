import { clsx } from "clsx";
import { useState } from "react";
import { DocumentTable } from "@/components/documents/DocumentTable";
import { FolderNameForm } from "@/components/documents/FolderNameForm";
import { UploadBox } from "@/components/documents/UploadBox";
import { Breadcrumbs } from "@/components/ui/Breadcrumbs";
import { Button } from "@/components/ui/Button";
import { Main } from "@/components/ui/Main";
import { useRoute } from "@/hooks/common/useRoute";
import { useDocuments } from "@/hooks/documents/useDocuments";
import { failureMessage } from "@/lib/documents/failureMessage";
import { groupByFolder } from "@/lib/documents/groupByFolder";
import { renameFolder } from "@/lib/documents/renameFolder";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";
import type { FolderScreenProps } from "./type";

/** One folder's documents, under a trail back to the top. A file added here is filed in the folder. Renaming the folder moves to its new name. */
export function FolderScreen({ folder }: FolderScreenProps) {
  const { documents, reload } = useDocuments();
  const { link, go } = useRoute();
  const [renaming, setRenaming] = useState(false);
  const groups = documents.status === "loaded" ? groupByFolder(documents.documents) : [];
  const here = groups.find((g) => g.folder === folder)?.documents ?? [];
  const folders = groups.map((g) => g.folder).filter((f) => f !== "");

  const rename = async (to: string): Promise<string | undefined> => {
    if (to === folder) {
      setRenaming(false);
      return undefined;
    }
    const renamed = await renameFolder(folder, to);
    if (!renamed.ok) return writeFailureMessage(renamed, "rename the folder");
    go({ screen: "folder", folder: to }, true);
    return undefined;
  };

  return (
    <Main>
      <div
        className={clsx(
          // layout
          "flex min-h-9 items-center gap-3",
          // spacing
          "mb-5",
        )}
      >
        {renaming ? (
          <FolderNameForm
            initial={folder}
            label="Folder name"
            onSave={rename}
            onCancel={() => {
              setRenaming(false);
            }}
          />
        ) : (
          <>
            <Breadcrumbs trail={[{ label: "Documents", link: link({ screen: "documents" }) }]} current={folder} heading />
            <Button
              type="button"
              tone="outline"
              className="shrink-0"
              onClick={() => {
                setRenaming(true);
              }}
            >
              Rename
            </Button>
          </>
        )}
      </div>
      <UploadBox folder={folder} onAdded={reload} />
      {documents.status === "loading" ? <p className="text-muted">Loading…</p> : null}
      {documents.status === "failed" ? <p className="text-error">{failureMessage(documents.failure)}</p> : null}
      {documents.status === "loaded" && here.length === 0 ? <p className="text-muted">No documents in this folder.</p> : null}
      {here.length === 0 ? null : <DocumentTable documents={here} folders={folders} onChanged={reload} />}
    </Main>
  );
}
