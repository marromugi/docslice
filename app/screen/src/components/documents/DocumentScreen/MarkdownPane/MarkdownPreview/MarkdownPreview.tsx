import { clsx } from "clsx";
import Markdown, { type Components } from "react-markdown";
import remarkGfm from "remark-gfm";
import { CodeBlock } from "./CodeBlock";
import { PictureName } from "./PictureName";
import { PreviewLink } from "./PreviewLink";
import type { MarkdownPreviewProps } from "./type";

const plugins = [remarkGfm];

/** A picture page.md links to is not loaded: the app doesn't serve the files beside page.md. A link within the page
 * or to a file beside page.md would leave this screen, so only a link to the web or to mail stays a link. A Mermaid
 * code block is drawn as its diagram. */
const components: Components = { img: PictureName, a: PreviewLink, pre: CodeBlock };

/** page.md as it reads. HTML tags written in it are left out, not rendered; the text between them stays. */
export function MarkdownPreview({ markdown }: MarkdownPreviewProps) {
  return (
    <div
      className={clsx(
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
      <Markdown remarkPlugins={plugins} components={components} skipHtml>
        {markdown}
      </Markdown>
    </div>
  );
}
