import { describe, expect, it } from "vitest";
import { shouldCloseOnBlur } from "./use-disclosure";

describe("shouldCloseOnBlur", () => {
  it.each([
    { name: "focus leaves the open disclosure", open: true, pointerDownInside: false, focusInside: false, want: true },
    { name: "a pointer press inside is still waiting for its click", open: true, pointerDownInside: true, focusInside: false, want: false },
    { name: "focus moves within the disclosure", open: true, pointerDownInside: false, focusInside: true, want: false },
    { name: "the disclosure is already closed", open: false, pointerDownInside: false, focusInside: false, want: false },
  ])("$name", ({ open, pointerDownInside, focusInside, want }) => {
    expect(shouldCloseOnBlur(open, pointerDownInside, focusInside)).toBe(want);
  });
});
