import { clsx } from "clsx";
import { useState } from "react";
import { Button } from "@/components/ui/Button";
import type { CommandLineProps } from "./type";

/** Shows a command line with a button that copies it. */
export function CommandLine({ command }: CommandLineProps) {
  const [copied, setCopied] = useState<"no" | "yes" | "failed">("no");
  const copy = () => {
    navigator.clipboard.writeText(command).then(
      () => {
        setCopied("yes");
      },
      () => {
        setCopied("failed");
      },
    );
  };
  return (
    <div className="flex flex-wrap items-center gap-2">
      <code
        className={clsx(
          // typography
          "text-[0.8125rem]",
          // wrapping
          "break-all",
        )}
      >
        {command}
      </code>
      <Button type="button" onClick={copy}>
        {copied === "yes" ? "Copied" : "Copy"}
      </Button>
      {copied === "failed" ? <span className="text-error">The browser didn't allow copying: select the line and copy it.</span> : null}
    </div>
  );
}
