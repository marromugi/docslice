import { clsx } from "clsx";
import { Select } from "@/components/ui/Select";
import { areaKind } from "@/lib/documents/areaKind";
import { kindChoices } from "./kindChoices";
import type { AreaKindProps } from "./type";

/** The kind the selected area is to have, to put in the draft as a box over the area; for an area that shares its
 * place with another, how to say it instead. */
export function AreaKind({ area, kind, shared, disabled, onKind }: AreaKindProps) {
  const name = `Area ${String(area.n)}`;
  return (
    <div role="group" aria-label={name} className="mr-3 flex shrink-0 items-center gap-2">
      <span className={clsx("shrink-0 text-xs font-semibold", areaKind(kind))}>{name}</span>
      {shared ? (
        <span className="text-xs text-muted">shares its place with another area: draw a box to give it a kind</span>
      ) : (
        <Select
          aria-label={`Kind of area ${String(area.n)}`}
          className="max-w-40 shrink-0"
          value={kind}
          disabled={disabled}
          onChange={(event) => {
            onKind(event.target.value);
          }}
        >
          {kindChoices(area, kind).map((choice) => (
            <option key={choice.value} value={choice.value}>
              {choice.label}
            </option>
          ))}
        </Select>
      )}
    </div>
  );
}
