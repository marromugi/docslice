import type { ReadState } from "@/hooks/documents/useRead";
import type { PageItem } from "../useDocumentScreen";

export type PageListProps = { pages: ReadState<PageItem[]> };
