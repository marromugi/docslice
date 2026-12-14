import { clsx } from "clsx";
import Markdown, { type Components } from "react-markdown";
import rehypeRaw from "rehype-raw";
import rehypeSanitize from "rehype-sanitize";
import remarkGfm from "remark-gfm";
import { CodeBlock } from "./CodeBlock";
import { htmlTableFootnotes } from "./htmlTableFootnotes";
import { onlyCliHtml } from "./onlyCliHtml";
import { PreviewLink } from "./PreviewLink";
import { PageFilesContext, PreviewPicture } from "./PreviewPicture";
import type { MarkdownPreviewProps } from "./type";

const plugins = [remarkGfm, htmlTableFootnotes];
/** Footnotes get their ids without a prefix: rehype-sanitize adds one to every id, and PreviewLink follows it. */
const toHtml = { clobberPrefix: "" };
/** A table written as HTML, as build writes one with merged cells, is drawn, and so are a line break and raised or
 * lowered text; what GitHub would strip from them, such as a script, is stripped. */
const htmlPlugins = [onlyCliHtml, rehypeRaw, rehypeSanitize];

/** A picture beside page.md is shown; one elsewhere is not loaded. A link within the page
 * or to a file beside page.md would leave this screen, so only a link to the web or to mail, and one between a footnote
 * and its mark, stays a link. A Mermaid
 * code block is drawn as its diagram. */
const components: Components = { img: PreviewPicture, a: PreviewLink, pre: CodeBlock };

/** page.md as it reads. */
export function MarkdownPreview({ markdown, files }: MarkdownPreviewProps) {
  return (
    <PageFilesContext value={files ?? null}>
      <div
        className={clsx(
          // layout: holds the footnotes' hidden heading, which is placed absolutely and would stretch the screen
          "relative",
          // spacing
          "px-5 py-4",
          // typography
          "text-[13px]/relaxed",
          // headings and paragraphs
          "[&_h1]:mt-4 [&_h1]:mb-2 [&_h1]:text-lg [&_h1]:font-bold [&_h2]:mt-4 [&_h2]:mb-2 [&_h2]:text-base [&_h2]:font-semibold [&_h3]:mt-3 [&_h3]:mb-1 [&_h3]:font-semibold [&_p]:my-2",
          // lists and quotes
          "[&_ol]:list-decimal [&_ol]:pl-5 [&_ul]:list-disc [&_ul]:pl-5 [&_blockquote]:my-2 [&_blockquote]:border-l-2 [&_blockquote]:border-line [&_blockquote]:pl-3 [&_blockquote]:text-muted",
          // code
          "[&_code]:font-mono [&_code]:text-xs [&_pre]:my-2 [&_pre]:overflow-auto [&_pre]:rounded [&_pre]:bg-ground [&_pre]:p-2",
          // tables
          "[&_table]:my-2 [&_table]:border-collapse [&_td]:border [&_td]:border-line [&_td]:px-1.5 [&_td]:py-0.5 [&_th]:border [&_th]:border-line [&_th]:bg-ground [&_th]:px-1.5 [&_th]:py-0.5",
          // links
          "[&_a]:text-accent [&_a]:underline",
        )}
      >
        <Markdown remarkPlugins={plugins} remarkRehypeOptions={toHtml} rehypePlugins={htmlPlugins} components={components}>
          {markdown}
        </Markdown>
      </div>
    </PageFilesContext>
  );
}
