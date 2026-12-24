export type TidyScreenProps = { id: number };

/** What is looked at: a place of proposal n, or of the change of the person's own or the thing noticed at that index. */
export type Looked = { of: "proposal" | "noticed" | "own"; n: number; place: number };
