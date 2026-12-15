import { useState } from "react";
import { useRoute } from "@/hooks/common/useRoute";
import type { ReadState } from "@/hooks/documents/useRead";
import { doubtAreas } from "@/lib/documents/doubtAreas";
import { fileKind } from "@/lib/documents/fileKind";
import type { Shown } from "@/lib/documents/draftItems";
import { noteBox } from "@/lib/documents/noteBox";
import { pageTitle } from "@/lib/documents/pageTitle";
import { pictureUrl } from "@/lib/documents/pictureUrl";
import type { DocumentPages } from "@/lib/documents/readDocument";
import type { Page } from "@/lib/documents/readPage";
import { linesOfArea } from "./linesOfArea";
import { pageItems } from "./pageItems";
import type { PageItem } from "./pageItems";
import type { UseDocumentScreen } from "./type";

/** The detail screen's state: the selected area, and what the screen shows of the document and the page. Moving to
 * another page clears the selection. */
export function useDocumentScreen(id: number, page: number, document: ReadState<DocumentPages>, shown: ReadState<Page>): UseDocumentScreen {
  const { link } = useRoute();
  const [selection, setSelection] = useState<{ page: number; area: number } | null>(null);
  // Adjusted while rendering, not in an Effect, so the new page never renders with the old page's selection.
  const [shownPage, setShownPage] = useState(page);
  if (shownPage !== page) {
    setShownPage(page);
    setSelection(null);
  }
  const selected = selection !== null && selection.page === page ? selection.area : null;
  const read = shown.status === "loaded" ? shown.value : undefined;
  const doubts = read === undefined || read.state === "unbuilt" ? null : read.doubts;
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
  const shownAreas: Shown | null =
    read?.state === "built" ? { page, size: read.size, areas: read.areas.map((area) => ({ area, box: noteBox(area, read.size, "") })) } : null;
  return {
    name: document.status === "loaded" ? document.value.document.name : null,
    slides: document.status === "loaded" && fileKind(document.value.document) === "pptx",
    trail: [
      { label: "Documents", link: link({ screen: "documents" }) },
      ...(folder === "" ? [] : [{ label: folder, link: link({ screen: "folder", folder }) }]),
    ],
    pages,
    title: pageTitle(page, summary?.name ?? null),
    areaCount: read?.state === "built" ? read.areas.length : null,
    doubtCount: doubts === null ? null : doubts.length,
    doubts,
    picture: pictureUrl(id, page),
    doubted: new Set(doubts?.flatMap(doubtAreas)),
    selected,
    select: (area) => {
      setSelection(area === null ? null : { page, area });
    },
    lines: linesOfArea(read, selected),
    shown: shownAreas,
    areaNumbers: read?.state === "built" ? read.areas.map((area) => area.n) : [],
    selectedArea: shownAreas?.areas.find(({ area }) => area.n === selected) ?? null,
  };
}
