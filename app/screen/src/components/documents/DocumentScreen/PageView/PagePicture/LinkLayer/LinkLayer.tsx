import { clsx } from "clsx";
import { useId } from "react";
import { areaKind } from "@/lib/documents/areaKind";
import type { LinkLayerProps } from "./type";

const percent = (v: number) => `${String(v * 100)}%`;

/** The links between boxes and areas, over the picture: an arrow from each linked box to what it is linked to, in the
 * box's color, solid for a note on it and dashed for one referred to from it, as drawn.png draws them. Each is a
 * button that selects its box; Delete takes the link off. The link being dragged out is a line to the pointer, with
 * what it would go to framed. */
export function LinkLayer({ links, selected, linking, onSelect, onUnlink }: LinkLayerProps) {
  const id = useId();
  return (
    <svg aria-label="Links" role="group" className="pointer-events-none absolute inset-0 size-full overflow-visible">
      {links.map((link) => (
        <g key={link.index} className={areaKind(link.kind)}>
          <marker id={`${id}-${String(link.index)}`} viewBox="0 0 10 10" refX="9" refY="5" markerWidth="5" markerHeight="5" orient="auto-start-reverse">
            <path d="M0,0 L10,5 L0,10 z" className="fill-current" />
          </marker>
          <line
            x1={percent(link.from[0])}
            y1={percent(link.from[1])}
            x2={percent(link.end[0])}
            y2={percent(link.end[1])}
            markerEnd={`url(#${id}-${String(link.index)})`}
            strokeDasharray={link.as === "refer" ? "7 5" : undefined}
            className={clsx("stroke-current", selected === link.index ? "stroke-4" : "stroke-[2.5]")}
          />
          <line
            data-line
            role="button"
            tabIndex={0}
            aria-pressed={selected === link.index}
            aria-label={`Link from Box ${link.letter} to ${link.to}: ${link.as === "on" ? "a note on it" : "referred to from it"}`}
            x1={percent(link.from[0])}
            y1={percent(link.from[1])}
            x2={percent(link.end[0])}
            y2={percent(link.end[1])}
            onClick={() => {
              onSelect(link.index);
            }}
            onKeyDown={(event) => {
              if (event.key === "Enter" || event.key === " ") onSelect(link.index);
              else if (event.key === "Delete" || event.key === "Backspace") onUnlink(link.index);
              else return;
              event.preventDefault();
              event.stopPropagation();
            }}
            className={clsx(
              // the pointer takes it along a band wider than the line
              "[pointer-events:stroke] cursor-pointer stroke-transparent stroke-[12]",
              // focus
              "outline-none focus-visible:stroke-current/30",
            )}
          />
        </g>
      ))}
      {linking === null ? null : (
        <g className="text-accent">
          <line
            x1={percent(linking.from[0])}
            y1={percent(linking.from[1])}
            x2={percent(linking.end[0])}
            y2={percent(linking.end[1])}
            strokeDasharray="4 4"
            className="stroke-current stroke-2"
          />
          {linking.target === null ? null : (
            <rect
              x={percent(linking.target.at[0])}
              y={percent(linking.target.at[1])}
              width={percent(linking.target.at[2])}
              height={percent(linking.target.at[3])}
              className="fill-current/10 stroke-current stroke-3"
            />
          )}
        </g>
      )}
    </svg>
  );
}
