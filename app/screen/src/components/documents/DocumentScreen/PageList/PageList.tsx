import { clsx } from "clsx";
import { PageListItem } from "./PageListItem";
import type { PageListProps } from "./type";

/** The document's pages, each a link to it. */
export function PageList({ pages }: PageListProps) {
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
        {pages.map((item) => (
          <PageListItem key={item.n} item={item} />
        ))}
      </ol>
    </nav>
  );
}
