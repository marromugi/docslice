export type FolderPickerProps = {
  /** The document to move. */
  id: number;
  /** The folder it is in; empty for none. */
  folder: string;
  /** Every named folder, to pick from. */
  folders: string[];
  /** Called once the document has moved. */
  onMoved: () => void;
};
