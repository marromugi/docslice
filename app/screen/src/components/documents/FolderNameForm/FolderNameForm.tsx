import { clsx } from "clsx";
import { useState } from "react";
import { Button } from "@/components/ui/Button";
import { Note } from "@/components/ui/Note";
import { TextInput } from "@/components/ui/TextInput";
import type { FolderNameFormProps } from "./type";

/** A field to name a folder, with Save and Cancel. Escape cancels too. */
export function FolderNameForm({ initial, label, onSave, onCancel }: FolderNameFormProps) {
  const [name, setName] = useState(initial);
  const [saving, setSaving] = useState(false);
  const [failure, setFailure] = useState<string | undefined>(undefined);
  const trimmed = name.trim();

  const save = async () => {
    if (trimmed === "" || saving) return;
    setSaving(true);
    setFailure(undefined);
    const failed = await onSave(trimmed);
    setSaving(false);
    setFailure(failed);
  };

  return (
    <form
      className={clsx(
        // layout
        "inline-flex flex-wrap items-center gap-1.5",
      )}
      onSubmit={(event) => {
        event.preventDefault();
        void save();
      }}
    >
      <TextInput
        aria-label={label}
        value={name}
        maxLength={100}
        autoFocus
        disabled={saving}
        onChange={(event) => {
          setName(event.currentTarget.value);
        }}
        onKeyDown={(event) => {
          if (event.key === "Escape") onCancel();
        }}
      />
      <Button type="submit" tone="accent" disabled={trimmed === "" || saving}>
        Save
      </Button>
      <Button type="button" tone="outline" disabled={saving} onClick={onCancel}>
        Cancel
      </Button>
      {failure === undefined ? null : (
        <Note role="alert" tone="error" className="w-full">
          {failure}
        </Note>
      )}
    </form>
  );
}
