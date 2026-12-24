import { clsx } from "clsx";
import { memo } from "react";
import Markdown, { type Components } from "react-markdown";
import remarkGfm from "remark-gfm";
import { Block } from "../Block";
import { blocks } from "./blocks";
import { CodeBlock } from "./CodeBlock";
import { PreviewLink } from "./PreviewLink";
import { PreviewPicture } from "./PreviewPicture";
import { WideTable } from "./WideTable";
import type { WrittenMarkdownProps } from "./type";

const plugins = [remarkGfm];
const htmlPlugins = [blocks];
const components: Components = { section: Block, img: PreviewPicture, a: PreviewLink, pre: CodeBlock, table: WideTable };
const plains: Components = {
  ...components,
  section: ({ children, node }) => (
    <section data-from={String(node?.properties.dataFrom)} data-to={String(node?.properties.dataTo)} className="mb-4">
      {children}
    </section>
  ),
};
const insides: Components = { ...components, section: ({ children }) => children };

export const prose = clsx(
  // typography
  "text-[15px]/[1.75]",
  // headings and paragraphs
  "[&_h1]:mb-2 [&_h1]:text-[23px]/snug [&_h1]:font-bold [&_h2]:mb-2 [&_h2]:text-lg [&_h2]:font-semibold [&_h3]:mb-1 [&_h3]:text-base [&_h3]:font-semibold",
  // lists and quotes
  "[&_ol]:list-decimal [&_ol]:pl-6 [&_ul]:list-disc [&_ul]:pl-6 [&_blockquote]:border-l-2 [&_blockquote]:border-line [&_blockquote]:pl-3 [&_blockquote]:text-muted",
  // code
  "[&_code]:font-mono [&_code]:text-[13px] [&_pre]:overflow-auto [&_pre]:rounded [&_pre]:bg-ground [&_pre]:p-3",
  // tables: a cell with nothing in it keeps its room, and one with words room for two letters a line
  "[&_table]:border-collapse [&_:is(td,th)]:h-8 [&_:is(td,th)]:min-w-6 [&_:is(td,th):not(:empty)]:min-w-[calc(2em+22px)] [&_:is(td,th)]:border [&_:is(td,th)]:border-control-line [&_:is(td,th)]:px-2.5 [&_:is(td,th)]:py-1 [&_:is(td,th)]:text-left [&_:is(td,th)]:align-top",
  // links, and the marks of footnotes
  "[&_a]:text-accent [&_a]:underline [&_sup]:font-semibold [&_sup]:text-accent [&_sup[title]]:cursor-help",
);

/** A document as it reads, in blocks; with inside, only what its blocks hold, and with plain, blocks nothing is said of. Drawn again only when its text changes, so
 * words chosen in it stay chosen. */
export const WrittenMarkdown = memo(function WrittenMarkdown({ markdown, inside = false, plain = false }: WrittenMarkdownProps) {
  return (
    <Markdown remarkPlugins={plugins} rehypePlugins={htmlPlugins} components={inside ? insides : plain ? plains : components}>
      {markdown}
    </Markdown>
  );
});
