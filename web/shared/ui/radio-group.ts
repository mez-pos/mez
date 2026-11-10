// Arrow keys for a group of radios drawn as buttons (TECH-20, ADR-403), and
// for a list of tabs (TECH-27), the way the WAI-ARIA radio group moves. The
// group is one tab stop, on the chosen radio (the first when none is
// chosen); Right and Down choose the
// next, Left and Up the one before, wrapping; Home and End the ends. A
// disabled radio is passed over. Choosing is the radio's own click, so an
// arrow does exactly what a tap would.
//
// Spread on the element with role="radiogroup":
//   <div role="radiogroup" aria-label="Payment method" {...radioGroup}>

import type { KeyboardEvent } from "react";

/**
 * Where a key moves among `count` radios from the one at `at` (-1 for none),
 * passing over those `skip` refuses; null for any other key, or when there is
 * nowhere else to go.
 */
export function radioStep(key: string, at: number, count: number, skip: (i: number) => boolean = () => false): number | null {
  let dir: 1 | -1;
  let from: number;
  switch (key) {
    case "ArrowRight":
    case "ArrowDown":
      [dir, from] = [1, at];
      break;
    case "ArrowLeft":
    case "ArrowUp":
      [dir, from] = [-1, at < 0 ? count : at];
      break;
    case "Home":
      [dir, from] = [1, -1];
      break;
    case "End":
      [dir, from] = [-1, count];
      break;
    default:
      return null;
  }
  for (let n = 1; n <= count; n++) {
    const i = (((from + dir * n) % count) + count) % count;
    if (skip(i)) continue;
    return i === at ? null : i;
  }
  return null;
}

const isOff = (el: HTMLElement): boolean => el.hasAttribute("disabled") || el.getAttribute("aria-disabled") === "true";

/**
 * One way of moving among a group's buttons by the arrows: radios that are
 * checked, or tabs that are selected (TECH-27), which move alike. Each group
 * kind is one tab stop, on its chosen one.
 */
function roving(role: "radio" | "tab", chosen: "aria-checked" | "aria-selected") {
  const membersIn = (group: HTMLElement): HTMLElement[] => Array.from(group.querySelectorAll<HTMLElement>(`[role="${role}"]`));

  /** One tab stop for the group: the chosen one, else the first that can be chosen. */
  const rove = (group: HTMLElement): void => {
    const members = membersIn(group);
    const stop = members.find((r) => r.getAttribute(chosen) === "true" && !isOff(r)) ?? members.find((r) => !isOff(r));
    for (const r of members) {
      const index = r === stop ? "0" : "-1";
      if (r.getAttribute("tabindex") !== index) r.setAttribute("tabindex", index);
    }
  };

  const watched = new WeakSet<HTMLElement>();

  /**
   * Keeps the tab stop on the chosen one as the choice changes, whoever
   * changes it. It watches the group rather than asking each for a
   * tabIndex, so a group takes it in one spread.
   */
  const watch = (group: HTMLElement | null): void => {
    if (!group || watched.has(group)) return;
    watched.add(group);
    rove(group);
    new MutationObserver(() => rove(group)).observe(group, {
      subtree: true,
      childList: true,
      attributes: true,
      attributeFilter: [chosen, "disabled", "aria-disabled"],
    });
  };

  const onKeyDown = (event: KeyboardEvent<HTMLElement>): void => {
    // With a modifier the key is the browser's or the system's: Alt+Left is Back.
    if (event.altKey || event.ctrlKey || event.metaKey) return;
    const members = membersIn(event.currentTarget);
    const focused = members.findIndex((r) => r === document.activeElement);
    const at = focused >= 0 ? focused : members.findIndex((r) => r.getAttribute(chosen) === "true");
    const next = radioStep(event.key, at, members.length, (i) => isOff(members[i] as HTMLElement));
    if (next === null) return;
    event.preventDefault();
    const member = members[next] as HTMLElement;
    member.focus();
    member.click();
  };

  return { ref: watch, onKeyDown } as const;
}

/** Spread on a role="radiogroup" element of radio buttons: arrow keys, and one tab stop. */
export const radioGroup = roving("radio", "aria-checked");

/**
 * Spread on a role="tablist" element of tab buttons (TECH-27): the WAI-ARIA
 * tabs pattern, as a radio group moves, the tab chosen as the arrow lands on
 * it. Each tab names its panel (`aria-controls`), and the panel is
 * role="tabpanel", labelled by the tab shown (`tabIds`).
 */
export const tabList = roving("tab", "aria-selected");

/** The ids a tab and the one panel its list shows share, from a base of `useId`. */
export function tabIds(base: string, tab: string | number): { tab: string; panel: string } {
  return { tab: `${base}-tab-${tab}`, panel: `${base}-panel` };
}
