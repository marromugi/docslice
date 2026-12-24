import { clsx } from "clsx";
import type { PlaceChoiceProps } from "./type";

/** The pages a change is made on, under the name of each document: pressing one shows it, and with several, a box
 * unchecked leaves one as it is. One is always left checked: to make none of them is to skip. */
export function PlaceChoice({ places, documents, looked, onLook, except, onExcept }: PlaceChoiceProps) {
  const ids = [...new Set(places.map((p) => p.document))];
  const taken = places.length - except.length;
  return ids.map((id) => {
    const name = documents.find((d) => d.id === id)?.name;
    return (
      <div key={id} className="mt-2 text-xs">
        <p className="truncate text-muted">{name ?? "A document deleted since"}</p>
        <ul className="mt-1 flex flex-wrap gap-1.5">
          {places.map((place, i) => {
            if (place.document !== id) return null;
            const left = except.includes(i + 1);
            const twice = places.filter((p) => p.document === id && p.page === place.page).length > 1;
            const label = `p. ${String(place.page)}${twice ? ` ${(place.words[0] ?? "").slice(0, 10)}` : ""}`;
            return (
              <li
                key={`${String(place.page)} ${place.words.join(" ")}`}
                className={clsx(
                  // layout
                  "inline-flex items-center gap-1.5",
                  // shape
                  "rounded-md border px-2 py-0.5",
                  // color
                  looked === i ? "border-accent bg-selected text-accent" : "border-control-line",
                )}
              >
                {onExcept === undefined || places.length < 2 ? null : (
                  <input
                    type="checkbox"
                    aria-label={`Change ${label} of ${name ?? "a document deleted since"} too`}
                    checked={!left}
                    disabled={!left && taken === 1}
                    onChange={() => {
                      onExcept(left ? except.filter((e) => e !== i + 1) : [...except, i + 1]);
                    }}
                  />
                )}
                <button
                  type="button"
                  aria-pressed={looked === i}
                  disabled={name === undefined}
                  className={clsx(left && "line-through")}
                  onClick={() => {
                    onLook(i);
                  }}
                >
                  {label}
                </button>
              </li>
            );
          })}
        </ul>
      </div>
    );
  });
}
