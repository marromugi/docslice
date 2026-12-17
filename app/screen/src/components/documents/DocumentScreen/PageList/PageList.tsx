import { clsx } from "clsx";
import { useId } from "react";
import { PageListItem } from "./PageListItem";
import type { PageListProps } from "./type";

/** The document's pages, each a link to it: those left out of the document are apart, below the others. */
export function PageList({ pages }: PageListProps) {
  const heading = useId();
  const left = pages.filter((item) => item.left);
  return (
    <nav
      aria-label="Pages"
      className={clsx(
        // layout
        "h-full overflow-auto",
        // spacing
        "py-2",
        // shape and color
        "border-r border-line bg-ground",
      )}
    >
      <ol>
        {pages
          .filter((item) => !item.left)
          .map((item) => (
            <PageListItem key={item.n} item={item} />
          ))}
      </ol>
      {left.length === 0 ? null : (
        <section aria-labelledby={heading} className="mt-2 border-t border-line pt-3">
          <h2 id={heading} className="px-3 pb-1 text-[11px] font-semibold text-faint">
            Hidden in the file, left out
          </h2>
          <ol>
            {left.map((item) => (
              <PageListItem key={item.n} item={item} />
            ))}
          </ol>
        </section>
      )}
    </nav>
  );
}
