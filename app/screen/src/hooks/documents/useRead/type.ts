import type { ReadFailure } from "@/lib/documents/getJson";

export type ReadState<T> = { status: "loading" } | { status: "loaded"; value: T } | { status: "failed"; failure: ReadFailure };
