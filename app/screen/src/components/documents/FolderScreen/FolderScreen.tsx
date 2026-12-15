import { clsx } from "clsx";
import { useState } from "react";
import { DocumentTable } from "@/components/documents/DocumentTable";
import { FolderNameForm } from "@/components/documents/FolderNameForm";
import { UploadBox } from "@/components/documents/UploadBox";
import { Breadcrumbs } from "@/components/ui/Breadcrumbs";
import { Button } from "@/components/ui/Button";
import { Main } from "@/components/ui/Main";
import { Note } from "@/components/ui/Note";
import { useRoute } from "@/hooks/common/useRoute";
import { useDocuments } from "@/hooks/documents/useDocuments";
import { failureMessage } from "@/lib/documents/failureMessage";
import { groupByFolder } from "@/lib/documents/groupByFolder";
import type { Document } from "@/lib/documents/parseDocument";
import { renameFolder } from "@/lib/documents/renameFolder";
import { setFolder } from "@/lib/documents/setFolder";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";
import type { FolderScreenProps } from "./type";

/** One folder's documents, under a trail back to the top. A file added here is filed in the folder; one the app had
 * already stays where it was. Renaming the folder moves to its new name. */
export function FolderScreen({ folder }: FolderScreenProps) {
  const { documents, reload } = useDocuments();
  const { link, go } = useRoute();
  const [renaming, setRenaming] = useState(false);
  const [filingProblem, setFilingProblem] = useState<string | null>(null);
  const groups = documents.status === "loaded" ? groupByFolder(documents.documents) : [];
  const here = groups.find((g) => g.folder === folder)?.documents ?? [];
  const folders = groups.map((g) => g.folder).filter((f) => f !== "");

  const onAdded = (document: Document, created: boolean) => {
    if (!created) {
      reload();
      return;
    }
    void setFolder(document.id, folder).then((filed) => {
      setFilingProblem(filed.ok ? null : writeFailureMessage(filed, `put ${document.name} in this folder`));
      reload();
    });
  };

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
      <UploadBox onAdded={onAdded} />
      {filingProblem === null ? null : (
        <Note role="alert" tone="error" className="mb-2">
          {filingProblem}
        </Note>
      )}
      {documents.status === "loading" ? <p className="text-muted">Loading…</p> : null}
      {documents.status === "failed" ? <p className="text-error">{failureMessage(documents.failure)}</p> : null}
      {documents.status === "loaded" && here.length === 0 ? <p className="text-muted">No documents in this folder.</p> : null}
      {here.length === 0 ? null : <DocumentTable documents={here} folders={folders} onMoved={reload} />}
    </Main>
  );
}
