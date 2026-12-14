type Node = { type: string; value?: string; children?: Node[] };

/** A whole table written as HTML, as build writes a table with merged cells, or a line break in a cell. */
const whole = /^(?:<table[\s>][\s\S]*<\/table>|<br\s*\/?>)\s*$/i;

const opening = /^<su[pb]>$/i;
const closing = /^<\/su[pb]>$/i;

/** The tags of raised and lowered text that open and close within one line, as the CLI writes them. */
function shiftPairs(siblings: Node[]): Set<Node> {
  const paired = new Set<Node>();
  let open: { closedBy: string; node: Node }[] = [];
  for (const node of siblings) {
    const value = node.value ?? "";
    if (node.type === "text" && value.includes("\n")) open = [];
    if (node.type !== "raw") continue;
    if (opening.test(value)) open.push({ closedBy: value.toLowerCase().replace("<", "</"), node });
    if (!closing.test(value)) continue;
    const match = open.findLast((one) => one.closedBy === value.toLowerCase());
    if (match === undefined) continue;
    paired.add(match.node).add(node);
    open = open.slice(0, open.indexOf(match));
  }
  return paired;
}

function prune(node: Node): void {
  if (node.children === undefined) return;
  const pairs = shiftPairs(node.children);
  node.children = node.children.filter((child) => child.type !== "raw" || pairs.has(child) || whole.test(child.value?.trim() ?? ""));
  node.children.forEach(prune);
}

/** Leaves out the HTML written in page.md except what the CLI writes: a whole table, a line break, and raised or lowered
 * text. Any other tag, such as one the text only names, would change the page around it. */
export function onlyCliHtml() {
  return prune;
}
