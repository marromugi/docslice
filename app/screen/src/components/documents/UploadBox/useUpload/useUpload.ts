import { useRef, useState } from "react";
import { rememberSentToHerdr } from "@/lib/documents/sentToHerdr";
import { uploadDocument } from "@/lib/documents/uploadDocument";
import type { UploadState } from "./type";

/** Sends the file a person gives, one at a time, to be added to folder, and calls onAdded once the app has it. */
export function useUpload(folder: string, onAdded: () => void): { state: UploadState; upload: (files: readonly File[]) => void } {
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
    uploadDocument(file, folder)
      .finally(() => {
        busy.current = false;
      })
      .then(
        (result) => {
          if (!result.ok) {
            setState({ status: "failed", name: file.name, failure: result.failure });
            return;
          }
          if (result.queued) rememberSentToHerdr(result.document);
          setState({ status: "added", document: result.document, created: result.created, queued: result.queued });
          onAdded();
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
