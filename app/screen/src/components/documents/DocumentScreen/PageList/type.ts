import type { ReadState } from "@/hooks/documents/useRead";
import type { PageItem } from "@/components/documents/DocumentScreen/useDocumentScreen";

export type PageListProps = { pages: ReadState<PageItem[]> };
