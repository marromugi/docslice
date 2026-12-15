export type FolderNameFormProps = {
  /** What the field holds at first. */
  initial: string;
  /** The field's accessible name, such as "New folder name". */
  label: string;
  /** Saves the name, trimmed and never empty; resolves to a message for the person when it failed, else undefined. */
  onSave: (name: string) => Promise<string | undefined>;
  onCancel: () => void;
};
