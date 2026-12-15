import { clsx } from "clsx";
import type { BreadcrumbsProps } from "./type";

/** Where this view sits: a link to each view above it, then its own name. */
export function Breadcrumbs({ trail, current, heading = false, className }: BreadcrumbsProps) {
  const name = current ?? "…";
  return (
    <nav aria-label="Breadcrumb" className={clsx("min-w-0", className)}>
      <ol
        className={clsx(
          // layout
          "flex min-w-0 items-center gap-1.5",
          // typography
          "text-[13px]",
        )}
      >
        {trail.map((crumb) => (
          <li key={crumb.link.href} className="flex shrink-0 items-center gap-1.5">
            <a {...crumb.link} className="text-accent hover:underline">
              {crumb.label}
            </a>
            <span aria-hidden="true" className="text-faint">
              ›
            </span>
          </li>
        ))}
        <li aria-current="page" className="min-w-0">
          {heading ? <h1 className="truncate text-[15px] font-semibold">{name}</h1> : <span className="block truncate">{name}</span>}
        </li>
      </ol>
    </nav>
  );
}
