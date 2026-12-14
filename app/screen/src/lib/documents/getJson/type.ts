/** Why something couldn't be read from the app. `missing`: the app has no such thing. */
export type ReadFailure = "unreachable" | "refused" | "missing" | "server" | "malformed";

export type Read<T> = { ok: true; value: T } | { ok: false; failure: ReadFailure };
