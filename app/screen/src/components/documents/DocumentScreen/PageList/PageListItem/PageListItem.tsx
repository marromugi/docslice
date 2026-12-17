import { clsx } from "clsx";
import { Pill } from "@/components/ui/Pill";
import type { PageListItemProps } from "./type";

/** One page in the list: a small picture of it, its number and name, and how many questions wait in it. */
export function PageListItem({ item }: PageListItemProps) {
  return (
    <li>
      <a
        {...item.link}
        aria-current={item.current ? "page" : undefined}
        className={clsx(
          // layout
          "flex items-center gap-2.5",
          // spacing
          "px-3 py-2",
          // color
          item.current ? "bg-selected" : "hover:bg-white",
        )}
      >
        <span
          className={clsx(
            // size
            "h-9 w-12 shrink-0 overflow-hidden",
            // shape and color
            "rounded-sm border border-line bg-white",
            item.left && "opacity-50",
          )}
        >
          {/* A background, not an <img>: a page whose picture is missing shows nothing rather than a broken image. */}
          <span aria-hidden="true" className="block size-full bg-cover bg-top" style={{ backgroundImage: `url("${item.picture}")` }} />
        </span>
        <span className="min-w-0 flex-1">
          <span className="flex items-baseline gap-1.5">
            <span className="text-[11px] text-faint tabular-nums">{item.n}</span>
            <span className={clsx("truncate text-[13px]", item.current ? "font-semibold text-ink" : item.left ? "text-faint" : "text-ink")}>{item.title}</span>
          </span>
          {item.note === null ? null : <span className="block truncate text-[11px] text-faint">{item.note}</span>}
        </span>
        {item.questions > 0 ? (
          <Pill tone="warning" title={item.questions === 1 ? "1 question" : `${String(item.questions)} questions`}>
            {item.questions}
          </Pill>
        ) : null}
      </a>
    </li>
  );
}
