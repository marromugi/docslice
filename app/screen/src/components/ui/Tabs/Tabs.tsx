import { clsx } from "clsx";
import type { KeyboardEvent } from "react";
import type { TabsProps } from "./type";

/** A row of tabs over one panel. The arrow keys, Home and End move between them and select the one moved to. */
export function Tabs<K extends string>({ label, tabs, selected, onSelect, panel, tabId }: TabsProps<K>) {
  const move = (event: KeyboardEvent<HTMLDivElement>) => {
    const at = tabs.findIndex((t) => t.key === selected);
    const to = { ArrowRight: at + 1, ArrowLeft: at - 1, Home: 0, End: tabs.length - 1 }[event.key];
    if (to === undefined) return;
    event.preventDefault();
    const next = tabs[(to + tabs.length) % tabs.length];
    if (next === undefined) return;
    onSelect(next.key);
    document.getElementById(tabId(next.key))?.focus();
  };
  return (
    <div
      role="tablist"
      aria-label={label}
      onKeyDown={move}
      className={clsx(
        // layout
        "flex flex-wrap gap-x-1",
        // shape
        "border-b border-line",
      )}
    >
      {tabs.map((t) => {
        const on = t.key === selected;
        return (
          <button
            key={t.key}
            id={tabId(t.key)}
            type="button"
            role="tab"
            aria-selected={on}
            aria-controls={panel}
            tabIndex={on ? 0 : -1}
            onClick={() => {
              onSelect(t.key);
            }}
            className={clsx(
              // spacing
              "-mb-px px-3 py-2",
              // shape
              "border-b-2",
              // typography
              "text-[13px] font-medium whitespace-nowrap",
              // color
              on ? "border-accent text-accent" : "border-transparent text-muted hover:text-ink",
            )}
          >
            {t.label}
            {t.count === undefined ? null : (
              <span
                className={clsx(
                  // spacing
                  "ml-1.5 px-1.5 py-px",
                  // shape
                  "rounded-full",
                  // typography
                  "text-xs font-semibold tabular-nums",
                  // color
                  on ? "bg-selected text-accent" : "bg-ground text-muted",
                )}
              >
                {t.count}
              </span>
            )}
          </button>
        );
      })}
    </div>
  );
}
