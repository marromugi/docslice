import { clsx } from "clsx";
import type { MissingTextsProps } from "./type";

/** The texts of the file the last check found missing from page.md, each with how many of its times are left when some
 * are; nothing when none is missing. */
export function MissingTexts({ check }: MissingTextsProps) {
  const { missing, current } = check;
  if (missing.length === 0) return null;
  return (
    <details
      className={clsx(
        // layout: a long list scrolls inside, leaving page.md in sight
        "max-h-40 shrink-0 overflow-y-auto",
        // spacing
        "px-4 py-1.5",
        // typography and color
        "bg-warning-ground text-xs text-warning",
      )}
    >
      <summary className="cursor-pointer">
        {missing.length === 1 ? "1 text of the file is" : `${String(missing.length)} texts of the file are`} missing from page.md.
        {current ? null : " page.md has changed since it was checked."}
      </summary>
      <ul aria-label="Missing texts" className="mt-1 list-disc pl-4">
        {missing.map(({ text, now, built }) => (
          <li key={text} className="whitespace-pre-wrap">
            {text}
            {now > 0 ? ` (${String(now)} of ${String(built)})` : null}
          </li>
        ))}
      </ul>
    </details>
  );
}
