import type { Place } from "@/lib/documents/readView";

/** The blocks of a document as they are drawn: each names its lines in data-from and data-to. */
export const blockSelector = "section[data-from]";

const bare = (text: string) => text.replace(/\s+/g, "");

/** The lines a drawn block holds. */
export function linesOf(block: HTMLElement): { from: number; to: number } {
  return { from: Number(block.dataset.from), to: Number(block.dataset.to) };
}

function blocksIn(root: HTMLElement): HTMLElement[] {
  return [...root.querySelectorAll<HTMLElement>(blockSelector)];
}

/** The words of a block, without what the screen adds to it (data-added). */
function textsIn(block: HTMLElement): Text[] {
  const walk = document.createTreeWalker(block, NodeFilter.SHOW_TEXT, (node) =>
    node.parentElement?.closest("[data-added], style") == null ? NodeFilter.FILTER_ACCEPT : NodeFilter.FILTER_REJECT,
  );
  const out: Text[] = [];
  for (let node = walk.nextNode(); node !== null; node = walk.nextNode()) if (node instanceof Text) out.push(node);
  return out;
}

/** What a block reads, spaces at its ends aside. */
export function wordsOf(block: HTMLElement): string {
  return textsIn(block)
    .map((node) => node.data)
    .join("")
    .trim();
}

/** Where the words a place quotes are drawn now: near its lines, or else anywhere; null for a place that quotes none or
 * whose words are gone. Spaces and line breaks are not compared: what is drawn breaks lines its own way. */
export function rangeOf(root: HTMLElement, place: Place): Range | null {
  const want = bare(place.quote);
  if (want === "" || place.what === "screen") return null;
  const all = blocksIn(root);
  const near = all.filter((block) => {
    const { from, to } = linesOf(block);
    return to >= place.from && from <= place.to;
  });
  for (const among of [near, all]) {
    const letters: { node: Text; at: number }[] = [];
    let text = "";
    for (const node of among.flatMap(textsIn)) {
      for (let at = 0; at < node.data.length; at++) {
        const letter = node.data.charAt(at);
        if (/\s/.test(letter)) continue;
        letters.push({ node, at });
        text += letter;
      }
    }
    let from = -1;
    for (let k = among === near ? place.nth : 0; k >= 0; k--) {
      from = text.indexOf(want, from + 1);
      if (from < 0) break;
    }
    const first = letters[from];
    const last = letters[from + want.length - 1];
    if (first === undefined || last === undefined) continue;
    const range = document.createRange();
    range.setStart(first.node, first.at);
    range.setEnd(last.node, last.at + 1);
    return range;
  }
  return null;
}

/** The line a chart names a box or a labelled line on, for words chosen in it; null when the chart doesn't settle it. */
function lineInChart(at: Element, body: string, from: number, to: number): number | null {
  const lines = body.split("\n").slice(from - 1, to);
  const label = bare(at.closest(".edgeLabel")?.textContent ?? "");
  if (label !== "") {
    const on = lines.flatMap((line, i) => {
      const plain = bare(line)
        .replace(/<\/?(?:br|sup)\/?>/g, "")
        .replace(/\|"(.*?)"\|/g, "|$1|");
      return plain.includes(`|${label}|`) ? [from + i] : [];
    });
    return on.length === 1 ? (on[0] ?? null) : null;
  }
  const id = /(p\d+(?:s\d+|[A-Z]{1,3}\d+))(?!\d)/.exec(at.closest("g.node, g.cluster")?.id ?? "")?.[1];
  if (id === undefined) return null;
  const named = lines.findIndex((line) => new RegExp(`\\b${id}\\s*[\\[({>]`).test(line));
  const i = named >= 0 ? named : lines.findIndex((line) => new RegExp(`\\b${id}\\b`).test(line));
  return i < 0 ? null : from + i;
}

/** The words the person has chosen in the document drawn in root, whose text is body, and where they are drawn; null
 * when none are. */
export function chosenIn(root: HTMLElement, body: string): { place: Place; range: Range } | null {
  const selection = getSelection();
  if (selection === null || selection.rangeCount === 0 || selection.isCollapsed) return null;
  const range = selection.getRangeAt(0);
  const { startContainer, startOffset, endContainer, endOffset } = range;
  if (!root.contains(range.commonAncestorContainer)) return null;
  const touched = (node: Text) => range.intersectsNode(node) && !(node === endContainer && endOffset === 0) && !(node === startContainer && startOffset === node.length);
  const blocks = blocksIn(root).filter((block) => textsIn(block).some(touched));
  const quote = selection.toString().trim();
  const first = blocks[0];
  const last = blocks.at(-1);
  if (first === undefined || last === undefined || quote === "") return null;
  let { from } = linesOf(first);
  let { to } = linesOf(last);

  // The same words may stand more than once in these lines: which of them these are.
  const texts = blocks.flatMap(textsIn);
  const before = document.createRange();
  before.setStart(first, 0);
  before.setEnd(startContainer, startOffset);
  const ahead = bare(
    texts
      .filter((node) => before.intersectsNode(node))
      .map((node) => (node === startContainer ? node.data.slice(0, startOffset) : node.data))
      .join(""),
  ).length;
  const text = bare(texts.map((node) => node.data).join(""));
  let nth = 0;
  for (let i = text.indexOf(bare(quote)); i >= 0 && i < ahead; i = text.indexOf(bare(quote), i + 1)) nth++;

  if (first === last) {
    const within = range.commonAncestorContainer;
    const at = within instanceof Element ? within : within.parentElement;
    const line = at === null ? null : lineInChart(at, body, from, to);
    if (line !== null) from = to = line;
  }
  return { place: { from, to, what: "", quote, nth }, range };
}
