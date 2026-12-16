import { useRoute } from "@/hooks/common/useRoute";
import type { ReadState } from "@/hooks/documents/useRead";
import { pageTitle } from "@/lib/documents/pageTitle";
import { pictureUrl } from "@/lib/documents/pictureUrl";
import type { DocumentPages } from "@/lib/documents/readDocument";
import { pageItems } from "./pageItems";
import type { PageItem } from "./pageItems";
import type { UseDocumentScreen } from "./type";

/** What the detail screen shows of the document and the page. */
export function useDocumentScreen(id: number, page: number, document: ReadState<DocumentPages>): UseDocumentScreen {
  const { link } = useRoute();
  const folder = document.status === "loaded" ? document.value.document.folder : "";
  const summary = document.status === "loaded" ? document.value.pages.find((p) => p.n === page) : undefined;
  const pages: ReadState<PageItem[]> =
    document.status === "loaded"
      ? {
          status: "loaded",
          value: pageItems(
            document.value.pages,
            page,
            (n) => pictureUrl(id, n),
            (n) => link({ screen: "document", id, page: n }),
          ),
        }
      : document;
  return {
    name: document.status === "loaded" ? document.value.document.name : null,
    trail: [
      { label: "Documents", link: link({ screen: "documents" }) },
      ...(folder === "" ? [] : [{ label: folder, link: link({ screen: "folder", folder }) }]),
    ],
    pages,
    title: pageTitle(page, summary?.name ?? null),
    picture: pictureUrl(id, page),
  };
}
