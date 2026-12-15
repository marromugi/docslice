import { clsx } from "clsx";
import { useRef } from "react";
import { Button } from "@/components/ui/Button";
import { Note } from "@/components/ui/Note";
import { boxesCounted } from "./boxesCounted";
import type { TakeBackBoxesProps } from "./type";

/** A button that takes back every box and note on the page's areas, once the person has said so in a dialog that counts
 * them and says what stays. The button opens it even while a change is being saved: leaving a field saves it, and the
 * click that left it would be lost on a button disabled meanwhile. */
export function TakeBackBoxes({ boxes, disabled, onTakeBack }: TakeBackBoxesProps) {
  const dialog = useRef<HTMLDialogElement>(null);
  const counted = boxesCounted(boxes);
  return (
    <>
      <Button
        tone="outline"
        className="ml-auto shrink-0 text-xs/4 whitespace-nowrap"
        onClick={() => {
          dialog.current?.showModal();
        }}
      >
        Take back all…
      </Button>
      <dialog
        ref={dialog}
        aria-label="Take back all"
        className={clsx(
          // layout
          "m-auto w-96 max-w-[calc(100%-2rem)]",
          // spacing
          "p-4",
          // shape
          "rounded-md border border-line",
          // typography and color
          "bg-white text-[13px]/5 text-ink backdrop:bg-black/40",
        )}
      >
        <p className="font-semibold">Take back {counted} on this page?</p>
        <p className="mt-2">Any sent before are taken back too, with the next send. Then draw the areas as they should be: a box changes only the areas it covers.</p>
        <Note className="mt-2">Your words about the whole page stay, and so do answers and notes on doubts and flows.</Note>
        <div className="mt-4 flex justify-end gap-2">
          <Button
            tone="outline"
            onClick={() => {
              dialog.current?.close();
            }}
          >
            Keep them
          </Button>
          <Button
            tone="accent"
            disabled={disabled}
            onClick={() => {
              dialog.current?.close();
              onTakeBack();
            }}
          >
            Take back {counted}
          </Button>
        </div>
      </dialog>
    </>
  );
}
