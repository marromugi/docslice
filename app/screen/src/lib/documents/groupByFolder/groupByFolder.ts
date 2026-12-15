import type { Document } from "@/lib/documents/parseDocument";
import type { FolderGroup } from "./type";

/** Splits documents by folder: the named folders in name order, then those in none. Each keeps the order given. A
 * group with no documents is left out. */
export function groupByFolder(documents: Document[]): FolderGroup[] {
  const groups = new Map<string, Document[]>();
  for (const d of documents) {
    const group = groups.get(d.folder);
    if (group === undefined) groups.set(d.folder, [d]);
    else group.push(d);
  }
  const named = [...groups.keys()].filter((f) => f !== "").sort((a, b) => a.localeCompare(b));
  const out = named.map((folder) => ({ folder, documents: groups.get(folder) ?? [] }));
  const none = groups.get("");
  if (none !== undefined) out.push({ folder: "", documents: none });
  return out;
}
