export type UsePagePicture = {
  /** The picture has loaded. */
  loaded: boolean;
  /** The picture couldn't be loaded. */
  failed: boolean;
  onLoad: () => void;
  onError: () => void;
};
