/** Why the app didn't do what was asked. `said`: it answered why, in words for people (`message`). */
export type WriteFailure = { failure: "unreachable" } | { failure: "refused" } | { failure: "malformed" } | { failure: "said"; message: string };

export type Written<T> = { ok: true; value: T } | ({ ok: false } & WriteFailure);
