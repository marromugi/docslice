import { clsx } from "clsx";
import { useRef } from "react";
import { Button } from "@/components/ui/Button";
import type { GiveUpProps } from "./type";

/** A button that gives a tidying up, once a dialog has said what that leaves and the person has agreed. */
export function GiveUp({ making, onGiveUp }: GiveUpProps) {
  const dialog = useRef<HTMLDialogElement>(null);
  const close = () => {
    dialog.current?.close();
  };
  return (
    <>
      <Button
        type="button"
        tone="outline"
        className="ml-auto"
        onClick={() => {
          dialog.current?.showModal();
        }}
      >
        Give up
      </Button>
      <dialog
        ref={dialog}
        aria-label="Give this tidying up?"
        className={clsx(
          // layout
          "m-auto w-full max-w-md",
          // shape
          "rounded-md border border-line p-5",
          // color
          "bg-white text-ink backdrop:bg-black/40",
        )}
      >
        <h2 className="text-base font-semibold">Give this tidying up?</h2>
        <p className="mt-2">
          {making ? "Pages changed already stay as they are, and what is left is not made. " : "What Claude finds from here on is not kept. "}It can&apos;t be taken up again. Its pane in herdr closes; a Claude Code you pasted the line into doesn&apos;t stop by itself.
        </p>
        <div className="mt-4 flex justify-end gap-2">
          <Button type="button" tone="outline" onClick={close}>
            Cancel
          </Button>
          <Button
            type="button"
            tone="danger"
            onClick={() => {
              close();
              onGiveUp();
            }}
          >
            Give it up
          </Button>
        </div>
      </dialog>
    </>
  );
}
