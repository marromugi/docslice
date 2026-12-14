type Node = { type: string; value?: string; identifier?: string; label?: string; children?: Node[]; data?: { hName: string } };

/** A whole table written as HTML, as build writes a table with merged cells. */
export const wholeTable = /^<table[\s>][\s\S]*<\/table>\s*$/i;

/** The element around a table whose footnote marks are read. No HTML element has its name, so rehype-sanitize leaves it
 * out and keeps the table. */
export const footnotedTable = "docslice-footnoted-table";

/** A comment or an element whose content is not read as HTML, to the end when nothing closes it, or a tag, none of which
 * holds a mark; or else a mark, its label captured. */
const tagOrMark = /<!--[\s\S]*?(?:-->|$)|<(script|style|textarea|title|xmp|iframe|noembed|noframes|noscript)\b[\s\S]*?(?:<\/\1\s*>|$)|<\/?[a-z](?:"[^"]*"|'[^']*'|[^'">])*>|<[!?/][^>]*>|\[\^([^\s[\]]+)\]/gi;

function definedIn(node: Node): string[] {
  const own = node.type === "footnoteDefinition" && node.identifier !== undefined ? [node.identifier.toUpperCase()] : [];
  return [...own, ...(node.children ?? []).flatMap(definedIn)];
}

/** The table's HTML cut at each mark of a defined footnote, with a footnote reference in the mark's place. */
function cutAtMarks(html: string, defined: Set<string>): Node[] {
  const parts: Node[] = [];
  let from = 0;
  for (const match of html.matchAll(tagOrMark)) {
    const label = match[2];
    if (label === undefined || !defined.has(label.toUpperCase())) continue;
    parts.push({ type: "html", value: html.slice(from, match.index) }, { type: "footnoteReference", identifier: label.toLowerCase(), label });
    from = match.index + match[0].length;
  }
  return [...parts, { type: "html", value: html.slice(from) }];
}

function readMarks(node: Node, defined: Set<string>): void {
  node.children = node.children?.map((child) => {
    if (child.type !== "html" || child.value === undefined || !wholeTable.test(child.value.trim())) {
      readMarks(child, defined);
      return child;
    }
    const parts = cutAtMarks(child.value, defined);
    return parts.length === 1 ? child : { type: footnotedTable, children: parts, data: { hName: footnotedTable } };
  });
}

/** Reads the footnote marks in a table written as HTML, which Markdown leaves as text. A mark without a definition stays
 * text. */
export function htmlTableFootnotes() {
  return (root: Node) => {
    readMarks(root, new Set(definedIn(root)));
  };
}
