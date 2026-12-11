import { useDocuments } from "@/hooks/documents/useDocuments";
import type { ListFailure } from "@/lib/documents";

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

function failureMessage(failure: ListFailure): string {
  switch (failure) {
    case "unreachable":
      return "The app can't be reached. Check that docslice-app is still running, then reload.";
    case "refused":
      return "The app refused this page. Open the URL docslice-app printed when it started.";
    case "server":
      return "The app couldn't read its database. Its terminal says why.";
    case "malformed":
      return "The app answered in a form this page doesn't understand. Reload; if it persists, rebuild docslice-app.";
    default: {
      const unknown: never = failure;
      throw new Error(`no message for list failure ${String(unknown)}`);
    }
  }
}
