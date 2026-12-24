import { clsx } from "clsx";
import { useId, useRef, useState } from "react";
import { CommandLine } from "@/components/documents/CommandLine";
import { Button } from "@/components/ui/Button";
import { TextInput } from "@/components/ui/TextInput";
import { tidyCommand } from "@/lib/documents/tidyCommand";
import type { StartTidyProps } from "./type";

/** A button that opens how to have a folder or a document looked over for what to tidy: what to ask of this time alone,
 * and the line to paste into Claude Code. */
export function StartTidy({ target, name, label, why, drops = [] }: StartTidyProps) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [wish, setWish] = useState("");
  const field = useId();
  const command = tidyCommand(target, wish);
  return (
    <>
      <Button
        type="button"
        tone="outline"
        className="whitespace-nowrap"
        aria-label={`${label}: ${name}`}
        disabled={why !== null}
        title={why ?? undefined}
        onClick={() => {
          dialog.current?.showModal();
        }}
      >
        {label}
      </Button>
      <dialog
        ref={dialog}
        aria-label={`Tidy ${name}`}
        className={clsx(
          // layout
          "m-auto w-full max-w-lg",
          // shape
          "rounded-md border border-line p-5",
          // color
          "bg-white text-ink backdrop:bg-black/40",
        )}
      >
        <h2 className="text-base font-semibold wrap-anywhere">Tidy {name}</h2>
        <p className="mt-2 text-[13px] text-muted">Claude reads the reviewed documents and proposes how to tidy their form. Nothing is changed until you answer.</p>
        {drops.length === 0 ? null : <p className="mt-2 rounded-[5px] bg-warning-ground px-2 py-1 text-[13px] text-warning">Proposals being made or waiting for your answer are dropped: {drops.join(", ")}</p>}
        <label htmlFor={field} className="mt-4 mb-1 block text-[13px] font-medium">
          Only for this time (optional)
        </label>
        <TextInput
          id={field}
          className="w-full"
          value={wish}
          onChange={(event) => {
            setWish(event.target.value);
          }}
        />
        <p className="mt-4 mb-1 text-[13px]">Paste this line into Claude Code:</p>
        {/* a new line starts with nothing copied */}
        <CommandLine key={command} command={command} />
        <div className="mt-4 flex justify-end">
          <Button
            type="button"
            tone="outline"
            onClick={() => {
              dialog.current?.close();
            }}
          >
            Close
          </Button>
        </div>
      </dialog>
    </>
  );
}
