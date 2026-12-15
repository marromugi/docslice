import { clsx } from "clsx";
import { CommandLine } from "@/components/documents/CommandLine";
import { DocumentProgress } from "@/components/documents/DocumentProgress";
import { FileKindIcon } from "@/components/documents/FileKindIcon";
import { UploadBox } from "@/components/documents/UploadBox";
import { Main } from "@/components/ui/Main";
import { useRoute } from "@/hooks/common/useRoute";
import { useDocuments } from "@/hooks/documents/useDocuments";
import { failureMessage } from "@/lib/documents/failureMessage";
import { fileKind } from "@/lib/documents/fileKind";
import { sliceCommand } from "@/lib/documents/sliceCommand";

/** The documents the app knows: add one, see where each stands, and copy the line that slices it. */
export function DocumentsScreen() {
  const { documents, reload } = useDocuments();
  const { link } = useRoute();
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
      <UploadBox onAdded={reload} />
      {documents.status === "loading" ? <p className="text-muted">Loading…</p> : null}
      {documents.status === "failed" ? <p className="text-error">{failureMessage(documents.failure)}</p> : null}
      {documents.status === "loaded" ? (
        documents.documents.length === 0 ? (
          <p className="text-muted">No documents yet.</p>
        ) : (
          <table
            className={clsx(
              // layout
              "w-full border-collapse",
              // each cell
              "[&_:is(th,td)]:border-b [&_:is(th,td)]:border-line [&_:is(th,td)]:px-3 [&_:is(th,td)]:py-2 [&_:is(th,td)]:text-left",
              // header cells
              "[&_th]:font-semibold [&_th]:text-muted",
            )}
          >
            <thead>
              <tr>
                <th className="w-3/5">Name</th>
                <th>Progress</th>
                <th className="whitespace-nowrap">Slice in Claude Code</th>
              </tr>
            </thead>
            <tbody>
              {documents.documents.map((d) => (
                <tr key={d.id}>
                  <td>
                    <div className="grid grid-cols-[auto_1fr] items-center gap-x-1.5">
                      <FileKindIcon kind={fileKind(d)} />
                      <a {...link({ screen: "document", id: d.id, page: 1 })} className="text-accent hover:underline">
                        {d.name}
                      </a>
                      <span className={clsx("col-start-2", "text-xs text-muted")}>Added {d.createdAt.toLocaleString()}</span>
                    </div>
                  </td>
                  <td>
                    <DocumentProgress id={d.id} />
                  </td>
                  <td>{d.file === "" ? <span className="text-muted">No copy of the file: add it again.</span> : <CommandLine command={sliceCommand(d.file, d.work)} hideCommand />}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )
      ) : null}
    </Main>
  );
}
