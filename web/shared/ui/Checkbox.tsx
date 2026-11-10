// The kit's checkbox (TECH-34, ADR-528): the browser's own box, ticked in
// ink rather than its blue, with the kit's focus ring rather than its own
// 1px one, at one size. The label round it is what a finger taps, 44px tall
// at least, as `CheckField`'s is. Back office only, so not in ui/index.ts.

import type { InputHTMLAttributes } from "react";
import { cx } from "./cx";
import { focusField } from "./focus";

/** The box's look, for a box drawn in place. */
export const checkboxClass = cx("size-5 shrink-0 cursor-pointer accent-accent disabled:cursor-default", focusField);

export function Checkbox({ className, ...props }: Omit<InputHTMLAttributes<HTMLInputElement>, "type">) {
  return <input type="checkbox" {...props} className={cx(checkboxClass, className)} />;
}
