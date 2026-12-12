import { clsx } from "clsx";
import { Pill } from "@/components/ui/Pill";
import { doubtAreas } from "@/lib/documents/doubtAreas";
import type { DoubtCardProps } from "./type";

/** One doubt: what build asks, the areas it is about (each selects its area), the answers it offers, and its note. */
export function DoubtCard({ doubt, onSelectArea }: DoubtCardProps) {
  return (
    <article
      className={clsx(
        // shape
        "rounded-md border border-line",
        // spacing
        "px-3 py-2",
        // typography
        "text-[13px]",
      )}
    >
      <header className="flex flex-wrap items-center gap-1.5">
        <Pill tone="warning">{doubt.id}</Pill>
        {doubtAreas(doubt).map((area) => (
          <button
            key={area}
            type="button"
            onClick={() => {
              onSelectArea(area);
            }}
            className="rounded-sm border border-line px-1.5 text-xs text-accent hover:bg-selected"
          >
            Area {area}
          </button>
        ))}
      </header>
      <p className="mt-1.5 whitespace-pre-wrap">{doubt.what}</p>
      {doubt.options === null ? null : (
        <ul className="mt-1 list-disc pl-5">
          {doubt.options.map((option) => (
            <li key={option.value}>
              {option.says} <code className="font-mono text-xs text-muted">{option.value}</code>
            </li>
          ))}
        </ul>
      )}
      {doubt.write === null ? null : <p className="mt-1 text-xs text-muted">{doubt.write}</p>}
      <p className="mt-1 text-xs text-faint">Answers: {doubt.choices.join(", ")}</p>
      {doubt.note === null ? null : <p className="mt-1 text-xs whitespace-pre-wrap text-muted">Note: {doubt.note}</p>}
    </article>
  );
}
