import { useId } from "react";
import { tabs as style } from "./style";
import type { TabsProps } from "./type";

/** A row of tabs over the selected tab's content. */
export function Tabs<T extends string>({ tabs, value, onChange, children, className, "aria-label": label }: TabsProps<T>) {
  const id = useId();
  const { base, list, count, panel } = style();
  return (
    <div className={base({ className })}>
      <div role="tablist" aria-label={label} className={list()}>
        {tabs.map((tab) => (
          <button
            key={tab.value}
            id={`${id}-${tab.value}`}
            type="button"
            role="tab"
            aria-selected={tab.value === value}
            aria-controls={`${id}-panel`}
            className={style({ selected: tab.value === value }).tab()}
            onClick={() => {
              onChange(tab.value);
            }}
          >
            {tab.label}
            {tab.count === undefined ? null : <span className={count()}>{tab.count}</span>}
          </button>
        ))}
      </div>
      <div id={`${id}-panel`} role="tabpanel" aria-labelledby={`${id}-${value}`} className={panel()}>
        {children}
      </div>
    </div>
  );
}
