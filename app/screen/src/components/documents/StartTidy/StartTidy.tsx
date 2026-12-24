import { clsx } from "clsx";
import { useId, useRef, useState } from "react";
import { CommandLine } from "@/components/documents/CommandLine";
import { Button } from "@/components/ui/Button";
import { Select } from "@/components/ui/Select";
import { TextInput } from "@/components/ui/TextInput";
import { useRoute } from "@/hooks/common/useRoute";
import { startTidy, type TidyModel } from "@/lib/documents/tidies";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";
import type { StartTidyProps } from "./type";

/** A button that opens how to have a folder or a document written anew as a clean copy: which model writes, what to ask of
 * this time alone, and the button that starts it in a pane of herdr, then moving to the tidying's page. When herdr takes no work, the line
 * to paste into Claude Code. */
export function StartTidy({ of, name, label, why, drops = [] }: StartTidyProps) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [wish, setWish] = useState("");
  const [model, setModel] = useState<TidyModel>("haiku");
  const field = useId();
  const { go } = useRoute();
  const [starting, setStarting] = useState(false);
  const [command, setCommand] = useState<string | null>(null);
  const [problem, setProblem] = useState<string | null>(null);
  const begin = () => {
    setStarting(true);
    setProblem(null);
    void startTidy(of, wish.trim(), model).then((started) => {
      setStarting(false);
      if (!started.ok) setProblem(writeFailureMessage(started, "start tidying"));
      else if ("command" in started.value) setCommand(started.value.command);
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
          setCommand(null); // herdr may take work by now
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
        <p className="mt-2 text-[13px] text-muted">Claude writes a clean copy of the reviewed documents, changing their form and not their words. You review each page after, and can put any back.</p>
        {drops.length === 0 ? null : <p className="mt-2 rounded-[5px] bg-warning-ground px-2 py-1 text-[13px] text-warning">A clean copy not reviewed yet is dropped, and its pages go back first: {drops.join(", ")}</p>}
        <label htmlFor={`${field}-model`} className="mt-4 mb-1 block text-[13px] font-medium">
          Written by
        </label>
        <Select
          id={`${field}-model`}
          value={model}
          disabled={starting}
          onChange={(event) => {
            setModel(event.target.value === "sonnet" ? "sonnet" : "haiku");
            setCommand(null);
          }}
        >
          <option value="haiku">Haiku</option>
          <option value="sonnet">Sonnet, when Haiku&apos;s copy is not good enough</option>
        </Select>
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
            setCommand(null);
          }}
        />
        {command === null ? null : (
          <div role="status">
            <p className="mt-4 mb-1 text-[13px]">herdr isn&apos;t taking work, so paste this line into Claude Code:</p>
            <CommandLine command={command} />
          </div>
        )}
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
          {command === null ? (
            <Button type="button" tone="accent" disabled={starting} onClick={begin}>
              {starting ? "Starting…" : "Start"}
            </Button>
          ) : null}
        </div>
      </dialog>
    </>
  );
}
