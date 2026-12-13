import { clsx } from "clsx";
import { areaKind } from "@/lib/documents/areaKind";
import type { DrawnBoxFrameProps } from "./type";

/** A box a person drew, as the draft holds it: a thick frame in its kind's color (dashed for ?, shaded for omit) with
 * its letter and kind inside its top left corner, a button that selects it. */
export function DrawnBoxFrame({ box, selected, onSelect }: DrawnBoxFrameProps) {
  const [left, top, width, height] = box.box.at;
  const { kind, said } = box.box;
  return (
    <div
      className={clsx(
        // place: under the pointer only where its tag is, so the areas beneath stay clickable
        "pointer-events-none absolute",
        // color
        areaKind(kind),
      )}
      style={{ left: `${String(left * 100)}%`, top: `${String(top * 100)}%`, width: `${String(width * 100)}%`, height: `${String(height * 100)}%` }}
    >
      <svg aria-hidden="true" className="absolute inset-0 size-full overflow-visible">
        <rect
          width="100%"
          height="100%"
          strokeDasharray={kind === "?" ? "8 5" : undefined}
          className={clsx("stroke-current stroke-4", kind === "omit" || selected ? "fill-current/20" : "fill-current/5")}
        />
      </svg>
      <button
        type="button"
        aria-pressed={selected}
        aria-label={`Box ${box.letter}, ${kind}${said === "" ? "" : `: ${said}`}`}
        onClick={() => {
          onSelect(box.index);
        }}
        className={clsx(
          // place: inside the frame's top left corner
          "pointer-events-auto absolute top-0 left-0",
          // shape
          "px-1.5",
          // color
          "bg-current",
          selected ? "ring-2 ring-current ring-offset-1" : null,
        )}
      >
        <span className="text-[11px]/4 font-semibold whitespace-nowrap text-white">
          {box.letter} {kind}
        </span>
      </button>
    </div>
  );
}
