import { segmentedControl } from "./style";
import type { SegmentedControlProps } from "./type";

/** A row of buttons of which one is pressed: the value shown. */
export function SegmentedControl<T extends string>({ options, value, onChange, className, ...props }: SegmentedControlProps<T>) {
  return (
    <div role="group" className={segmentedControl().base({ className })} {...props}>
      {options.map((option) => (
        <button
          key={option.value}
          type="button"
          aria-pressed={option.value === value}
          className={segmentedControl({ pressed: option.value === value }).option()}
          onClick={() => {
            onChange(option.value);
          }}
        >
          {option.label}
        </button>
      ))}
    </div>
  );
}
