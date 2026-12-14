type Node = { type: string; value?: string; children?: Node[] };

/** A whole table written as HTML, as build writes a table with merged cells, or a line break in a cell. */
const kept = /^(?:<table[\s>][\s\S]*<\/table>|<br\s*\/?>)\s*$/i;

function prune(node: Node): void {
  if (node.children === undefined) return;
  node.children = node.children.filter((child) => child.type !== "raw" || kept.test(child.value?.trim() ?? ""));
  node.children.forEach(prune);
}

/** Leaves out the HTML written in page.md, as before, except a whole table and a line break: any other tag, such as one
 * the text only names, would change the page around it. */
export function onlyTablesAndBreaks() {
  return prune;
}
