import { clsx } from "clsx";
import { type KeyboardEvent, useEffect, useLayoutEffect, useRef } from "react";
import { Icon } from "@/components/ui/Icon";
import type { MenuProps } from "./type";

const margin = 8;

/** A menu at a point of the window, kept within it. It closes when an entry is chosen, on Escape or Tab, and on
 * anything done elsewhere; the keyboard then goes back to where it was. */
export function Menu({ x, y, groups, onClose }: MenuProps) {
  const menu = useRef<HTMLDivElement>(null);
  const before = useRef<Element | null>(null);

  useLayoutEffect(() => {
    const element = menu.current;
    if (element === null) return;
    const within = (at: number, size: number, room: number) => `${String(Math.max(margin, Math.min(at, room - size - margin)))}px`;
    element.style.left = within(x, element.offsetWidth, window.innerWidth);
    element.style.top = within(y, element.offsetHeight, window.innerHeight);
    before.current ??= document.activeElement;
    element.focus();
  }, [x, y]);

  useEffect(() => {
    const gone = new AbortController();
    const on = (type: string, act: (event: Event) => void) => {
      window.addEventListener(type, act, { signal: gone.signal, capture: true });
    };
    on("pointerdown", (event) => {
      if (event.target instanceof Node && menu.current?.contains(event.target) === true) return;
      onClose();
    });
    on("scroll", onClose);
    on("resize", onClose);
    // A press in a framed page takes the keyboard there and tells this window nothing else.
    on("blur", (event) => {
      if (event.target === window) onClose();
    });
    return () => {
      gone.abort();
    };
  }, [onClose]);

  const close = () => {
    onClose();
    if (before.current instanceof HTMLElement) before.current.focus();
  };
  const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    const items = [...event.currentTarget.querySelectorAll("button")];
    const now = items.findIndex((item) => item === document.activeElement);
    const to: Partial<Record<string, number>> = {
      ArrowDown: (now + 1) % items.length,
      ArrowUp: (now <= 0 ? items.length : now) - 1,
      Home: 0,
      End: items.length - 1,
    };
    const next = to[event.key];
    if (next !== undefined) items[next]?.focus();
    else if (event.key === "Escape" || event.key === "Tab") close();
    else return;
    event.preventDefault();
  };

  return (
    <div
      ref={menu}
      role="menu"
      tabIndex={-1}
      onKeyDown={onKeyDown}
      className={clsx(
        // layout
        "fixed z-20 min-w-56",
        // shape and color
        "rounded-xl border border-line bg-white shadow-lg outline-none",
        // spacing
        "p-1.5",
      )}
    >
      {groups
        .filter((entries) => entries.length > 0)
        .map((entries, i) => (
          <div key={entries[0]?.label} role="group" className={i === 0 ? undefined : "mt-1.5 border-t border-line pt-1.5"}>
            {entries.map(({ icon, label, act }) => (
              <button
                key={label}
                type="button"
                role="menuitem"
                onPointerDown={(event) => {
                  event.preventDefault(); // the words chosen stay chosen
                }}
                onClick={() => {
                  onClose();
                  act();
                }}
                className={clsx(
                  // layout
                  "flex w-full items-center gap-3 rounded-md px-2.5 py-1.5",
                  // typography
                  "text-left text-sm",
                  // color
                  "outline-none hover:bg-ground focus-visible:bg-ground",
                )}
              >
                <Icon name={icon} />
                {label}
              </button>
            ))}
          </div>
        ))}
    </div>
  );
}
