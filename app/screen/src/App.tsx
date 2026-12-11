import { useDocuments } from "@/hooks/documents/useDocuments";
import { failureMessage } from "@/lib/documents/failureMessage";

export function App() {
  const documents = useDocuments();
  return (
    <main>
      <h1>Documents</h1>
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
                <th>WORK folder</th>
              </tr>
            </thead>
            <tbody>
              {documents.documents.map((d) => (
                <tr key={d.id}>
                  <td>{d.name}</td>
                  <td>{d.createdAt.toLocaleString()}</td>
                  <td className="path">{d.work}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )
      ) : null}
    </main>
  );
}
