export type UploadBoxProps = {
  /** The folder a file is added to; empty for none. */
  folder: string;
  /** Called once the app has answered with a document: the one added, or the one of that name already there. */
  onAdded: () => void;
};
