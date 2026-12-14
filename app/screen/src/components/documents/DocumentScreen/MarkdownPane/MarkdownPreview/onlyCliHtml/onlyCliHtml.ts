type Node = { type: string; value?: string; children?: Node[] };

const lineBreak = /^<br\s*\/?>\s*$/i;

/** A whole table written as HTML, as build writes a table with merged cells. */
const table = /^<table[\s>][\s\S]*<\/table>\s*$/i;

function raw(node: Node): string | null {
  return node.type === "raw" ? (node.value?.trim() ?? "") : null;
}

/** The tags of raised and lowered text that open and close within one line, as the CLI writes them. Tags are matched in
 * the order they are read, through the elements between them: Markdown can read the text of two marks as emphasis, which
 * takes in the closing tag of the first. */
function shiftPairs(root: Node): Set<Node> {
  const paired = new Set<Node>();
  let open: { tag: string; node: Node; parent: Node }[] = [];
  function walk(parent: Node): void {
    for (const node of parent.children ?? []) {
      const html = raw(node);
      if ((html !== null && lineBreak.test(html)) || node.value?.includes("\n")) open = [];
      if (html === "<sup>" || html === "<sub>") open.push({ tag: html, node, parent });
      if (html === "</sup>" || html === "</sub>") {
        const match = open.findLast((one) => one.tag === html.replace("/", ""));
        if (match !== undefined) open = open.slice(0, open.indexOf(match));
        if (match?.parent === parent) paired.add(match.node).add(node);
      }
      walk(node);
    }
  }
  walk(root);
  return paired;
}

function prune(node: Node, pairs: Set<Node>): void {
  if (node.children === undefined) return;
  node.children = node.children.filter((child) => {
    const html = raw(child);
    return html === null || pairs.has(child) || lineBreak.test(html) || table.test(html);
  });
  for (const child of node.children) prune(child, pairs);
}

/** Leaves out the HTML written in page.md except what the CLI writes: a whole table, a line break, and raised or lowered
 * text. Any other tag, such as one the text only names, would change the page around it. */
export function onlyCliHtml() {
  return (root: Node) => {
    prune(root, shiftPairs(root));
  };
}
