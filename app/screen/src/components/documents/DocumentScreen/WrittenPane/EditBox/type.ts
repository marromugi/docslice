export type EditBoxProps = {
  text: string;
  busy: boolean;
  onType: (text: string) => void;
  onSave: () => void;
};
