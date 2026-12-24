import { clsx } from "clsx";
import type { EditBoxProps } from "./type";

/** The page's whole document as text to edit. Command or Control with S saves it. */
export function EditBox({ text, busy, onType, onSave }: EditBoxProps) {
  return (
    <textarea
      aria-label="The document's Markdown"
      autoFocus
      spellCheck={false}
      readOnly={busy}
      value={text}
      onChange={(event) => {
        onType(event.target.value);
      }}
      onKeyDown={(event) => {
        if (event.key !== "s" || !(event.metaKey || event.ctrlKey)) return;
        event.preventDefault();
        onSave();
      }}
      className={clsx(
        // layout
        "min-h-0 w-full flex-1 resize-none px-5 pt-4 pb-[20vh]",
        // typography
        "font-mono text-[13px]/[1.6]",
        // color
        "bg-white text-ink focus:outline-none",
      )}
    />
  );
}
