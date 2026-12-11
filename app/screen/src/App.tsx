import { CommandLine } from "@/components/documents/CommandLine";
import { DocumentProgress } from "@/components/documents/DocumentProgress";
import { UploadBox } from "@/components/documents/UploadBox";
import { useDocuments } from "@/hooks/documents/useDocuments";
import { failureMessage } from "@/lib/documents/failureMessage";
import { sliceCommand } from "@/lib/documents/sliceCommand";

export function App() {
  const { documents, reload } = useDocuments();
  return (
    <main>
      <h1>Documents</h1>
      <UploadBox onAdded={reload} />
      {documents.status === "loading" ? <p className="note">Loading…</p> : null}
      {documents.status === "failed" ? <p className="note error">{failureMessage(documents.failure)}</p> : null}
      {documents.status === "loaded" ? (
        documents.documents.length === 0 ? (
          <p className="note">No documents yet.</p>
        ) : (
          <table>
            <thead>
              <tr>
                <th>Name</th>
                <th>Added</th>
                <th>Progress</th>
                <th>To slice it, paste into Claude Code</th>
              </tr>
            </thead>
            <tbody>
              {documents.documents.map((d) => (
                <tr key={d.id}>
                  <td>{d.name}</td>
                  <td>{d.createdAt.toLocaleString()}</td>
                  <td>
                    <DocumentProgress id={d.id} />
                  </td>
                  <td>{d.file === "" ? <span className="note">No copy of the file: add it again.</span> : <CommandLine command={sliceCommand(d.file, d.work)} />}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )
      ) : null}
    </main>
  );
}
