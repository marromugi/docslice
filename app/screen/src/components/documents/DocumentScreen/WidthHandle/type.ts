import type { UseDocumentWidth } from "../useDocumentWidth";

export type WidthHandleProps = UseDocumentWidth["handle"] & { width: number | null };
