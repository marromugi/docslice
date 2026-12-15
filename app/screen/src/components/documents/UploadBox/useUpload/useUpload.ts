import { useRef, useState } from "react";
import type { Document } from "@/lib/documents/parseDocument";
import { uploadDocument } from "@/lib/documents/uploadDocument";
import type { UploadState } from "./type";

/** Sends the file a person gives, one at a time, and calls onAdded once the app has it. */
export function useUpload(onAdded: (document: Document, created: boolean) => void): { state: UploadState; upload: (files: readonly File[]) => void } {
  const [state, setState] = useState<UploadState>({ status: "idle" });
  // A ref, not state: two drops in one task both run before a render would show the first one's state.
  const busy = useRef(false);
  const upload = (files: readonly File[]) => {
    if (busy.current) return;
    const [file] = files;
    if (file === undefined) return;
    if (files.length > 1) {
      setState({ status: "several" });
      return;
    }
    busy.current = true;
    setState({ status: "uploading", name: file.name });
    uploadDocument(file)
      .finally(() => {
        busy.current = false;
      })
      .then(
        (result) => {
          if (!result.ok) {
            setState({ status: "failed", name: file.name, failure: result.failure });
            return;
          }
          setState({ status: "added", document: result.document, created: result.created });
          onAdded(result.document, result.created);
        },
        (error: unknown) => {
          // Thrown from the updater so it surfaces at render, where the error boundary shows it.
          setState(() => {
            throw new Error(`uploading ${file.name} failed in a way uploadDocument does not return`, { cause: error });
          });
        },
      );
  };
  return { state, upload };
}
