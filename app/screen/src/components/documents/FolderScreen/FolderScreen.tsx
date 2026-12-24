import { clsx } from "clsx";
import { useState } from "react";
import { DocumentTable } from "@/components/documents/DocumentTable";
import { FolderNameForm } from "@/components/documents/FolderNameForm";
import { TidyStanding } from "@/components/documents/TidyStanding";
import { UploadBox } from "@/components/documents/UploadBox";
import { Breadcrumbs } from "@/components/ui/Breadcrumbs";
import { Button } from "@/components/ui/Button";
import { Main } from "@/components/ui/Main";
import { Note } from "@/components/ui/Note";
import { useRoute } from "@/hooks/common/useRoute";
import { useDocuments } from "@/hooks/documents/useDocuments";
import { useTidies } from "@/hooks/documents/useTidies";
import { failureMessage } from "@/lib/documents/failureMessage";
import { groupByFolder } from "@/lib/documents/groupByFolder";
import { readFailureMessage } from "@/lib/documents/readFailureMessage";
import { renameFolder } from "@/lib/documents/renameFolder";
import { tidyOfFolder, waitingIn } from "@/lib/documents/tidyOf";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";
import type { FolderScreenProps } from "./type";

/** One folder's documents, under a trail back to the top. A file added here is filed in the folder. Renaming the folder moves to its new name. */
export function FolderScreen({ folder }: FolderScreenProps) {
  const { documents, reload } = useDocuments();
  const tidies = useTidies();
  const { link, go } = useRoute();
  const [renaming, setRenaming] = useState(false);
  const groups = documents.status === "loaded" ? groupByFolder(documents.documents) : [];
  const here = groups.find((g) => g.folder === folder)?.documents ?? [];
  const reviewed = here.filter((d) => d.reviewed).length;
  const tidy = tidyOfFolder(tidies.value ?? [], folder);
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
          "flex min-h-9 flex-wrap items-center gap-x-3 gap-y-2",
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
            {tidies.value === undefined || here.length === 0 || tidy?.state === "proposed" ? null : (
              <div className="ml-auto shrink-0">
                <TidyStanding tidy={tidy} drops={waitingIn(tidies.value, here.map((d) => d.id))} target={folder} of={{ folder }} name={folder} start={`Tidy ${String(reviewed)} reviewed`} why={reviewed === 0 ? "Mark a document reviewed first" : null} />
              </div>
            )}
          </>
        )}
      </div>
      {tidies.failure === null ? null : <Note tone="error">{readFailureMessage(tidies.failure, "tidying")}</Note>}
      {tidy?.state === "proposed" ? (
        <div
          role="status"
          className={clsx(
            // layout
            "mb-5 flex flex-wrap items-center gap-x-3 gap-y-1",
            // shape
            "rounded-md border border-accent px-4 py-3",
            // color and typography
            "bg-selected text-[13px]",
          )}
        >
          <strong className="font-semibold">{tidy.proposals.length === 1 ? "1 proposal" : `${String(tidy.proposals.length)} proposals`} to tidy this folder</strong>
          <span className="text-muted">Nothing is changed until you answer.</span>
          <a {...link({ screen: "tidy", id: tidy.id })} className="ml-auto font-medium text-accent hover:underline">
            See proposals
          </a>
        </div>
      ) : null}
      <UploadBox folder={folder} onAdded={reload} />
      {documents.status === "loading" ? <p className="text-muted">Loading…</p> : null}
      {documents.status === "failed" ? <p className="text-error">{failureMessage(documents.failure)}</p> : null}
      {documents.status === "loaded" && here.length === 0 ? <p className="text-muted">No documents in this folder.</p> : null}
      {here.length === 0 ? null : <DocumentTable documents={here} folders={folders} tidies={tidies.value} onChanged={reload} />}
    </Main>
  );
}
