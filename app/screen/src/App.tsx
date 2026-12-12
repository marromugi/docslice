import { DocumentScreen } from "@/components/documents/DocumentScreen";
import { DocumentsScreen } from "@/components/documents/DocumentsScreen";
import { useRoute } from "@/hooks/common/useRoute";

/** The screen the URL names: the document list, or one document. */
export function App() {
  const { view } = useRoute();
  return view.screen === "document" ? <DocumentScreen key={view.id} id={view.id} page={view.page} /> : <DocumentsScreen />;
}
