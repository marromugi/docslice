import { clsx } from "clsx";
import { type KeyboardEvent, useState } from "react";
import type { MarkdownSourceProps } from "./type";

/** The number of the line above or below the one whose number holds the focus; null at either end. */
function beside(event: KeyboardEvent<HTMLElement>): HTMLElement | null {
  const line = event.currentTarget.closest("li");
  const next = event.key === "ArrowUp" ? line?.previousElementSibling : event.key === "ArrowDown" ? line?.nextElementSibling : null;
  return next?.querySelector("button") ?? null;
}

/** page.md line by line, with the lines chosen and those commented on marked. A line is chosen by its number, and more of
 * them by a drag over the numbers or a press with Shift. Tab stops at one number, and the arrow keys go to the others. */
export function MarkdownSource({ lines, disabled, choose, extend, press, moveOnto }: MarkdownSourceProps) {
  const [focused, setFocused] = useState(1);
  const stop = Math.min(focused, lines.length);
  return (
    <ol className="py-2 font-mono text-xs/5">
      {lines.map((line) => (
        <li
          key={line.n}
          aria-current={line.chosen ? "true" : undefined}
          className={clsx(
            // layout
            "grid grid-cols-[3rem_minmax(0,1fr)]",
            // marking
            line.chosen ? "bg-selected shadow-[inset_2px_0] shadow-accent" : line.commented ? "bg-warning-ground shadow-[inset_2px_0] shadow-warning-dot" : null,
          )}
          onPointerEnter={() => {
            moveOnto(line.n);
          }}
        >
          <button
            type="button"
            aria-label={line.commented ? `Line ${String(line.n)}, commented on` : `Line ${String(line.n)}`}
            aria-pressed={line.chosen}
            tabIndex={line.n === stop ? 0 : -1}
            disabled={disabled}
            className={clsx(
              // spacing and typography
              "pr-3 text-right text-faint select-none",
              // pointer
              "enabled:cursor-pointer enabled:hover:text-accent",
            )}
            onFocus={() => {
              setFocused(line.n);
            }}
            onPointerDown={(event) => {
              if (event.button === 0 && event.pointerType !== "touch" && !event.shiftKey) press(line.n);
            }}
            onClick={(event) => {
              // detail is 0 for a press of the keyboard, which keeps the focus here to go on choosing.
              (event.shiftKey ? extend : choose)(line.n, event.detail > 0);
            }}
            onKeyDown={(event) => {
              const next = beside(event);
              if (next === null) return;
              event.preventDefault();
              next.focus();
              if (event.shiftKey) extend(event.key === "ArrowUp" ? line.n - 1 : line.n + 1, false);
            }}
          >
            {line.n}
          </button>
          <span className="pr-4 break-all whitespace-pre-wrap">{line.text}</span>
        </li>
      ))}
    </ol>
  );
}
