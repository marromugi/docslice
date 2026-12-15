import { useState } from "react";
import { FolderNameForm } from "@/components/documents/FolderNameForm";
import { Note } from "@/components/ui/Note";
import { Select } from "@/components/ui/Select";
import { setFolder } from "@/lib/documents/setFolder";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";
import type { FolderPickerProps } from "./type";

/** The option that asks for a folder not made yet. No folder name holds a control character, so none is this. */
const newFolder = "\u0000new";

/** Picks the folder a document is filed in: none, one there is, or a new one named on the spot. */
export function FolderPicker({ id, folder, folders, onMoved }: FolderPickerProps) {
  const [naming, setNaming] = useState(false);
  const [moving, setMoving] = useState(false);
  const [failure, setFailure] = useState<string | undefined>(undefined);

  const move = async (to: string): Promise<string | undefined> => {
    const moved = await setFolder(id, to);
    if (!moved.ok) return writeFailureMessage(moved, "move the document");
    setNaming(false);
    onMoved();
    return undefined;
  };

  if (naming) {
    return (
      <FolderNameForm
        initial=""
        label="New folder name"
        onSave={move}
        onCancel={() => {
          setNaming(false);
        }}
      />
    );
  }
  return (
    <>
      <Select
        aria-label="Folder"
        value={folder}
        disabled={moving}
        onChange={(event) => {
          const to = event.currentTarget.value;
          if (to === newFolder) {
            setNaming(true);
            return;
          }
          setMoving(true);
          setFailure(undefined);
          void move(to).then((failed) => {
            setMoving(false);
            setFailure(failed);
          });
        }}
      >
        <option value="">No folder</option>
        {folders.map((f) => (
          <option key={f} value={f}>
            {f}
          </option>
        ))}
        <option value={newFolder}>New folder…</option>
      </Select>
      {failure === undefined ? null : (
        <Note role="alert" tone="error" className="mt-1">
          {failure}
        </Note>
      )}
    </>
  );
}
