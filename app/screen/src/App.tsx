import { DocumentScreen } from "@/components/documents/DocumentScreen";
import { DocumentsScreen } from "@/components/documents/DocumentsScreen";
import { FolderScreen } from "@/components/documents/FolderScreen";
import { useRoute } from "@/hooks/common/useRoute";

/** The screen the URL names: the top of the document list, one folder, or one document. */
export function App() {
  const { view } = useRoute();
  switch (view.screen) {
    case "document":
      return <DocumentScreen key={view.id} id={view.id} page={view.page} />;
    case "folder":
      return <FolderScreen key={view.folder} folder={view.folder} />;
    case "documents":
      return <DocumentsScreen />;
  }
}
