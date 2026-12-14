import { createContext } from "react";
import type { PageFiles } from "./type";

/** Where the preview finds the pictures beside page.md; none outside a page. */
export const PageFilesContext = createContext<PageFiles | null>(null);
