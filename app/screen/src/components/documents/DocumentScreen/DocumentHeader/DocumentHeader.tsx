import { clsx } from "clsx";
import { Button } from "@/components/ui/Button";
import { StateBadge } from "./StateBadge";
import type { DocumentHeaderProps } from "./type";

/** The detail screen's top bar: back to the list, the document's name and where its slicing stands. */
export function DocumentHeader({ name, progress, back }: DocumentHeaderProps) {
  return (
    <header
      className={clsx(
        // layout
        "flex h-full items-center gap-3",
        // spacing
        "px-4",
        // shape
        "border-b border-line",
      )}
    >
      <a {...back} className="shrink-0 text-[13px] text-accent hover:underline">
        ← Documents
      </a>
      <span aria-hidden="true" className="h-5 w-px shrink-0 bg-line" />
      <h1 className="truncate text-[15px] font-semibold">{name ?? "…"}</h1>
      <StateBadge progress={progress} />
      <Button tone="accent" className="ml-auto shrink-0" disabled title="Sending feedback comes in a later version">
        Send feedback
      </Button>
    </header>
  );
}
