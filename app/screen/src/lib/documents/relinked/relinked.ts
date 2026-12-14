import type { DrawnBox } from "@/lib/documents/reply";

/** box linked as link says, in place of any link it had; with link null, linked to nothing. */
export function relinked(box: DrawnBox, link: { as: "on" | "refer"; to: string | number } | null): DrawnBox {
  const { kind, at, said } = box;
  return link === null ? { kind, at, said } : { kind, at, said, as: link.as, to: link.to };
}
