import { usePolled, type UsePolled } from "@/hooks/documents/usePolled";
import { listTidies, type Tidy } from "@/lib/documents/tidies";

/** Every tidying but those given up, the one started last first, read again while the component is on screen. */
export function useTidies(): UsePolled<Tidy[]> {
  return usePolled(listTidies);
}
