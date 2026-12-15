import { useId } from "react";
import { Button } from "@/components/ui/Button";
import { Note } from "@/components/ui/Note";
import { TextArea } from "@/components/ui/TextArea";
import type { NoteFormProps } from "./type";
import { useNoteForm } from "@/hooks/documents/useNoteForm";

/** A note on the selected area, to put in the draft: of what was read from it on a flow that was read, else of how the
 * page is divided there. */
export function NoteForm({ page, selected, notes, disabled, onNote }: NoteFormProps) {
  const form = useNoteForm(selected, notes, onNote);
  const id = useId();
  if (selected === null) return <Note className="text-[13px]">Select an area on the page to write a note on it.</Note>;
  if (selected.box === null && !selected.area.flow) {
    return <Note className="text-[13px]">Area {selected.area.n} has no place on the page, or no width or height, so a note can&apos;t be put on it.</Note>;
  }
  return (
    <form
      className="flex flex-col gap-1.5"
      onSubmit={(event) => {
        event.preventDefault();
        form.add();
      }}
    >
      <label htmlFor={id} className="text-xs text-muted">
        Note on p{page} · Area {selected.area.n} {selected.area.kind}
      </label>
      <TextArea
        id={id}
        rows={3}
        placeholder={selected.area.flow ? "What was read wrong in the flow. To divide it otherwise, draw a box on the page" : "For example: this is a figure, not a table"}
        value={form.text}
        disabled={disabled}
        onChange={(event) => {
          form.write(event.target.value);
        }}
      />
      {form.replaces === null ? null : (
        <Note role="status" className="text-xs">
          The draft now holds another note on this area, and changing it replaces these words: {form.replaces}
        </Note>
      )}
      <Button type="submit" tone="outline" className="self-end" disabled={disabled || !form.canAdd}>
        {form.adds}
      </Button>
    </form>
  );
}
