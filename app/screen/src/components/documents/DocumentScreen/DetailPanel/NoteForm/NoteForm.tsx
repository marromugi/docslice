import { useId } from "react";
import { Button } from "@/components/ui/Button";
import { TextArea } from "@/components/ui/TextArea";
import type { NoteFormProps } from "./type";
import { useNoteForm } from "./useNoteForm";

/** A note to put in the draft, starting from the one the draft holds. */
export function NoteForm({ label, placeholder, kept, add, change, disabled, onNote }: NoteFormProps) {
  const form = useNoteForm(kept, onNote);
  const id = useId();
  return (
    <form
      className="flex flex-col gap-1.5"
      onSubmit={(event) => {
        event.preventDefault();
        form.add();
      }}
    >
      <label htmlFor={id} className="text-xs text-muted">
        {label}
      </label>
      <TextArea
        id={id}
        rows={3}
        placeholder={placeholder}
        value={form.text}
        disabled={disabled}
        onChange={(event) => {
          form.write(event.target.value);
        }}
      />
      <Button type="submit" tone="outline" className="self-end" disabled={disabled || !form.canAdd}>
        {kept === "" ? add : change}
      </Button>
    </form>
  );
}
