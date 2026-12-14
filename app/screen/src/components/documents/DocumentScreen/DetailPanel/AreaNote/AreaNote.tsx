import { Note } from "@/components/ui/Note";
import { NoteForm } from "../NoteForm";
import type { AreaNoteProps } from "./type";

/** A note on the selected area: of what was read from it on a flow, else of how the page is divided there. */
export function AreaNote({ page, selected, notes, disabled, onNote }: AreaNoteProps) {
  if (selected === null) return <Note className="text-[13px]">Select an area on the page to write a note on it.</Note>;
  const { area, box } = selected;
  const onFlow = area.kind === "flow";
  if (box === null && !onFlow) {
    return <Note className="text-[13px]">Area {area.n} has no place on the page, or no width or height, so a note can&apos;t be put on it.</Note>;
  }
  return (
    <NoteForm
      label={`Note on p${String(page)} · Area ${String(area.n)} ${area.kind}`}
      placeholder={onFlow ? "What was read wrong in the flow. To divide it otherwise, draw a box on the page" : "For example: this is a figure, not a table"}
      kept={notes.get(area.n) ?? ""}
      add="Add to the draft"
      change="Change it in the draft"
      disabled={disabled}
      onNote={(said) => {
        onNote(selected, said);
      }}
    />
  );
}
