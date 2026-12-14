import type { PageBox } from "@/lib/documents/pageBoxes";

/** How many of a page's boxes a person drew, and how many are notes on its areas, in words: "2 boxes and 1 note". */
export function boxesCounted(boxes: readonly PageBox[]): string {
  const notes = boxes.filter((box) => box.area !== null).length;
  const drawn = boxes.length - notes;
  const counted = (n: number, one: string, more: string) => (n === 0 ? [] : [n === 1 ? `1 ${one}` : `${String(n)} ${more}`]);
  return [...counted(drawn, "box", "boxes"), ...counted(notes, "note", "notes")].join(" and ");
}
