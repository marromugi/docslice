import { clsx } from "clsx";
import { useRef, useState } from "react";
import { Button } from "@/components/ui/Button";
import { Note } from "@/components/ui/Note";
import { deleteDocument } from "@/lib/documents/deleteDocument";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";
import type { DeleteDocumentProps } from "./type";

/** A button that deletes a document, once a dialog has said what goes with it and the person has agreed. */
export function DeleteDocument({ document, onChanged }: DeleteDocumentProps) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [deleting, setDeleting] = useState(false);
  const [failure, setFailure] = useState<string | undefined>(undefined);

  const confirm = async () => {
    setDeleting(true);
    setFailure(undefined);
    const deleted = await deleteDocument(document.id);
    setDeleting(false);
    if (!deleted.ok) {
      setFailure(writeFailureMessage(deleted, "delete the document"));
      // A second Escape closes the dialog past onCancel; the failure is shown all the same.
      if (dialog.current?.open === false) dialog.current.showModal();
      return;
    }
    dialog.current?.close();
    onChanged();
  };

  return (
    <>
      <Button
        type="button"
        tone="outline"
        aria-label={`Delete ${document.name}`}
        onClick={() => {
          dialog.current?.showModal();
        }}
      >
        Delete
      </Button>
      <dialog
        ref={dialog}
        aria-label={`Delete ${document.name}?`}
        onCancel={(event) => {
          if (deleting) event.preventDefault();
        }}
        onClose={() => {
          if (failure === undefined) return;
          setFailure(undefined);
          onChanged();
        }}
        className={clsx(
          // layout
          "m-auto w-full max-w-md",
          // shape
          "rounded-md border border-line p-5",
          // color
          "bg-white text-ink backdrop:bg-black/40",
        )}
      >
        <h2 className="text-base font-semibold wrap-anywhere">Delete {document.name}?</h2>
        <p className="mt-2">
          {document.kept
            ? "The app's copy of the file and everything sliced from it will be deleted. This can't be undone."
            : "It will be taken off the list, with the feedback and progress kept here. This can't be undone. The file and its WORK folder stay where they are."}
        </p>
        {failure === undefined ? null : (
          <Note role="alert" tone="error" className="mt-2 wrap-anywhere">
            {failure}
          </Note>
        )}
        <div className="mt-4 flex justify-end gap-2">
          <Button
            type="button"
            tone="outline"
            disabled={deleting}
            onClick={() => {
              dialog.current?.close();
            }}
          >
            Cancel
          </Button>
          <Button
            type="button"
            tone="danger"
            disabled={deleting}
            onClick={() => {
              void confirm();
            }}
          >
            Delete
          </Button>
        </div>
      </dialog>
    </>
  );
}
