import { clsx } from "clsx";
import { useId, useRef, useState } from "react";
import { CommandLine } from "@/components/documents/CommandLine";
import { Button } from "@/components/ui/Button";
import { TextInput } from "@/components/ui/TextInput";
import { useRoute } from "@/hooks/common/useRoute";
import { startTidy } from "@/lib/documents/tidies";
import { tidyCommand } from "@/lib/documents/tidyCommand";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";
import type { StartTidyProps } from "./type";

/** A button that opens how to have a folder or a document looked over for what to tidy: what to ask of this time alone,
 * and the button that starts it in a pane of herdr, then moving to the tidying's page. When herdr takes no work, the line
 * to paste into Claude Code. */
export function StartTidy({ target, of, name, label, why, drops = [] }: StartTidyProps) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [wish, setWish] = useState("");
  const field = useId();
  const command = tidyCommand(target, wish);
  const { go } = useRoute();
  const [starting, setStarting] = useState(false);
  const [byHand, setByHand] = useState(false);
  const [problem, setProblem] = useState<string | null>(null);
  const begin = () => {
    setStarting(true);
    setProblem(null);
    void startTidy(of, wish.trim()).then((started) => {
      setStarting(false);
      if (!started.ok) setProblem(writeFailureMessage(started, "start tidying"));
      else if (started.value === null) setByHand(true);
      else if (dialog.current?.open === true) go({ screen: "tidy", id: started.value.id });
    });
  };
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
          setByHand(false); // herdr may take work by now
          setProblem(null);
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
        {drops.length === 0 ? null : <p className="mt-2 rounded-[5px] bg-warning-ground px-2 py-1 text-[13px] text-warning">Proposals that wait for your answer are dropped: {drops.join(", ")}</p>}
        <label htmlFor={field} className="mt-4 mb-1 block text-[13px] font-medium">
          Only for this time (optional)
        </label>
        <TextInput
          id={field}
          className="w-full"
          value={wish}
          disabled={starting}
          onChange={(event) => {
            setWish(event.target.value);
          }}
        />
        {byHand ? (
          <div role="status">
            <p className="mt-4 mb-1 text-[13px]">herdr isn&apos;t taking work, so paste this line into Claude Code:</p>
            {/* a new line starts with nothing copied */}
            <CommandLine key={command} command={command} />
          </div>
        ) : null}
        {problem === null ? null : (
          <p role="alert" className="mt-3 text-[13px] text-error">
            {problem}
          </p>
        )}
        <div className="mt-4 flex justify-end gap-2">
          <Button
            type="button"
            tone="outline"
            onClick={() => {
              dialog.current?.close();
            }}
          >
            Close
          </Button>
          {byHand ? null : (
            <Button type="button" tone="accent" disabled={starting} onClick={begin}>
              {starting ? "Starting…" : "Start"}
            </Button>
          )}
        </div>
      </dialog>
    </>
  );
}
