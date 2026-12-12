import { clsx } from "clsx";
import { useId } from "react";
import { Button } from "@/components/ui/Button";
import { Pill } from "@/components/ui/Pill";
import { TextArea } from "@/components/ui/TextArea";
import { doubtAreas } from "@/lib/documents/doubtAreas";
import type { DoubtCardProps } from "./type";
import { useDoubtCard } from "./useDoubtCard";

/** One doubt: what build asks and the areas it is about, the answers it offers to put in the draft, a note to write
 * beside it instead, and what the draft holds for it. */
export function DoubtCard({ doubt, page, areas, draft, disabled, onAnswer, onRemove }: DoubtCardProps) {
  const card = useDoubtCard(doubt, page, areas, draft, onAnswer);
  const id = useId();
  return (
    <article
      aria-label={`Doubt ${doubt.id}`}
      className={clsx(
        // layout
        "flex flex-col gap-2",
        // shape
        "rounded-lg border border-line",
        // spacing
        "p-3",
        // typography
        "text-[13px]",
      )}
    >
      <header className="flex flex-wrap items-center gap-1.5">
        <Pill tone="warning">{doubt.id}</Pill>
        {doubtAreas(doubt).map((area) => (
          <span key={area} className="text-xs text-muted">
            Area {area}
          </span>
        ))}
      </header>
      <p className="whitespace-pre-wrap">{doubt.what}</p>
      {doubt.write === null ? null : <p className="text-xs text-muted">{doubt.write}</p>}
      {doubt.note === null ? null : <p className="text-xs whitespace-pre-wrap text-muted">Note: {doubt.note}</p>}
      <div role="group" aria-label="Answers" className="flex flex-wrap gap-1.5">
        {card.answers.map((answer) => (
          <Button key={answer.key} tone="outline" aria-pressed={answer.pressed} disabled={disabled} onClick={answer.choose}>
            {answer.label}
          </Button>
        ))}
        {card.kinds.length === 0 ? null : (
          <select
            aria-label="Make the area's kind"
            className="rounded-md border border-control-line bg-white px-2 py-1 text-[13px]/5"
            value={card.kind}
            disabled={disabled}
            onChange={(event) => {
              card.chooseKind(event.target.value);
            }}
          >
            <option value="" disabled>
              Make the area&apos;s kind…
            </option>
            {card.kinds.map((kind) => (
              <option key={kind.value} value={kind.value}>
                {kind.label}
              </option>
            ))}
          </select>
        )}
      </div>
      <label htmlFor={`${id}-note`} className="text-xs text-muted">
        Or write what you think. It goes to the agent as you wrote it, not read as an answer.
      </label>
      <TextArea
        id={`${id}-note`}
        rows={2}
        value={card.text}
        disabled={disabled}
        onChange={(event) => {
          card.write(event.target.value);
        }}
      />
      {card.drafted === null ? (
        <p className="text-xs text-faint">Nothing for this doubt is in the draft.</p>
      ) : (
        <p className="text-xs whitespace-pre-wrap text-muted">In the draft: {card.drafted}</p>
      )}
      <div className="flex justify-end gap-2">
        {card.drafted === null ? null : (
          <Button tone="outline" className="whitespace-nowrap" disabled={disabled} onClick={onRemove}>
            Take out
          </Button>
        )}
        <Button tone="outline" className="whitespace-nowrap" disabled={disabled || !card.canKeep} onClick={card.keep}>
          Keep the note
        </Button>
      </div>
    </article>
  );
}
