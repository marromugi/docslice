import { clsx } from "clsx";
import { DocumentTable } from "@/components/documents/DocumentTable";
import { FolderList } from "@/components/documents/FolderList";
import { UploadBox } from "@/components/documents/UploadBox";
import { Main } from "@/components/ui/Main";
import { Note } from "@/components/ui/Note";
import { useDocuments } from "@/hooks/documents/useDocuments";
import { useTidies } from "@/hooks/documents/useTidies";
import { failureMessage } from "@/lib/documents/failureMessage";
import { groupByFolder } from "@/lib/documents/groupByFolder";
import { readFailureMessage } from "@/lib/documents/readFailureMessage";

const sectionHeading = clsx(
  // typography
  "text-base font-semibold",
  // spacing
  "mt-6 mb-2",
);

/** The top of the list: the folders, each opened on a page of its own, then the documents in none. With no folder,
 * the documents alone, with no headings. */
export function DocumentsScreen() {
  const { documents, reload } = useDocuments();
  const tidies = useTidies();
  const groups = documents.status === "loaded" ? groupByFolder(documents.documents) : [];
  const named = groups.filter((g) => g.folder !== "");
  const unfiled = groups.find((g) => g.folder === "")?.documents ?? [];
  const folders = named.map((g) => g.folder);
  return (
    <Main>
      <h1
        className={clsx(
          // typography
          "text-2xl/[normal] font-bold",
          // spacing
          "mb-5",
        )}
      >
        Documents
      </h1>
      <UploadBox folder="" onAdded={reload} />
      {documents.status === "loading" ? <p className="text-muted">Loading…</p> : null}
      {documents.status === "failed" ? <p className="text-error">{failureMessage(documents.failure)}</p> : null}
      {documents.status === "loaded" && groups.length === 0 ? <p className="text-muted">No documents yet.</p> : null}
      {tidies.failure === null ? null : <Note tone="error">{readFailureMessage(tidies.failure, "tidying")}</Note>}
      {named.length === 0 ? null : (
        <>
          <h2 className={sectionHeading}>Folders</h2>
          <FolderList folders={named} tidies={tidies.value} />
          {unfiled.length === 0 ? null : <h2 className={sectionHeading}>Not in a folder</h2>}
        </>
      )}
      {unfiled.length === 0 ? null : <DocumentTable documents={unfiled} folders={folders} tidies={tidies.value} onChanged={reload} />}
    </Main>
  );
}
