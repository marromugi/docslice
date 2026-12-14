import type { At } from "@/lib/documents/reply";

/** What a box can be linked to: another box, by its letter, or an area, by its number; with where it sits on the
 * picture. */
export type Target = { to: string | number; at: At };
