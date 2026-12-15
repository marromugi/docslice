import type { DrawnBox, ToArea } from "@/lib/documents/reply";

/** What a box is linked to: a box by its letter, or an area by its number, with the area as it is now. */
export type LinkTo = { to: string | number; toArea?: ToArea };

/** box linked as link says, in place of any link it had; with link null, linked to nothing. */
export function relinked(box: DrawnBox, link: ({ as: "on" | "refer" } & LinkTo) | null): DrawnBox {
  const { kind, at, said, reshape } = box;
  const unlinked: DrawnBox = { kind, at, said, ...(reshape === undefined ? {} : { reshape }) };
  if (link === null) return unlinked;
  return { ...unlinked, as: link.as, to: link.to, ...(link.toArea === undefined ? {} : { toArea: link.toArea }) };
}
