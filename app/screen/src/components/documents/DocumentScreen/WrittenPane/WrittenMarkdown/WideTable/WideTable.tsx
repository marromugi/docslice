import type { ComponentProps } from "react";
import type { ExtraProps } from "react-markdown";

/** A table, moved sideways when it is wider than the pane. */
export function WideTable({ children, className }: ComponentProps<"table"> & ExtraProps) {
  return (
    <div className="overflow-x-auto">
      <table className={className}>{children}</table>
    </div>
  );
}
