// Search: debounced, clearable, keyboard-dismissible (docs/design/components.md).
//
// - Typing reports after `debounceMs` of quiet, so a menu of 400 items is not
//   filtered on every keystroke of "cappuccino".
// - Clear is a full tap target, and reports the empty query at once.
// - Escape clears; Escape on an empty field leaves it. Enter reports at once
//   and leaves the field, which drops a tablet's on-screen keyboard; unless
//   `onEnter` takes it (the till's "2 fc", ADR-436), when the field empties
//   and keeps the focus for the next.
// - `shortcut` names the key the page focuses it with, shown on a PC.
// - The input's text is 16px at least (tokens.css), so iOS does not zoom.

import { useEffect, useLayoutEffect, useMemo, useRef, useState, type KeyboardEvent, type RefObject } from "react";
import { cx } from "./cx";
import { focusButton } from "./focus";
import { fieldClass } from "./field";
import { debounce } from "./debounce";
import { CloseIcon, SearchIcon } from "./icons";

export interface SearchFieldProps {
  onSearch: (query: string) => void;
  /** Names the field for screen readers, and is its placeholder. */
  label: string;
  debounceMs?: number;
  initialQuery?: string;
  className?: string;
  /** Enter with this typed: true when it was acted on, so the field empties and keeps the focus. */
  onEnter?: (query: string) => boolean;
  /** The input, for a page that focuses it from a key. */
  inputRef?: RefObject<HTMLInputElement>;
  /** The key that focuses it ("/"): shown in the empty field where there is a pointer, so a keyboard. */
  shortcut?: string;
}

export function SearchField({ onSearch, label, debounceMs = 200, initialQuery = "", className, onEnter, inputRef, shortcut }: SearchFieldProps) {
  const [query, setQuery] = useState(initialQuery);
  const own = useRef<HTMLInputElement>(null);
  const input = inputRef ?? own;
  const latest = useRef(onSearch);
  useLayoutEffect(() => {
    latest.current = onSearch;
  });

  const report = useMemo(() => debounce((q: string) => latest.current(q.trim()), debounceMs), [debounceMs]);
  useEffect(() => () => report.cancel(), [report]);

  const change = (next: string) => {
    setQuery(next);
    report.call(next);
  };

  const clear = () => {
    setQuery("");
    report.cancel();
    latest.current("");
    input.current?.focus();
  };

  const keyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    if (event.key === "Escape" && query !== "") {
      // Handled here, so an enclosing modal does not also close.
      event.preventDefault();
      event.stopPropagation();
      clear();
    } else if (event.key === "Escape") {
      input.current?.blur();
    } else if (event.key === "Enter") {
      // Enter that ends an input method's word is the word's, not the search's.
      if (event.nativeEvent.isComposing) return;
      if (onEnter?.(query.trim())) {
        event.preventDefault();
        setQuery("");
        report.cancel();
        latest.current("");
        return;
      }
      report.flush();
      input.current?.blur();
    }
  };

  return (
    <div className={cx("relative flex items-center", className)}>
      <SearchIcon className="pointer-events-none absolute left-4 text-fg-muted" />
      <input
        ref={input}
        type="search"
        value={query}
        onChange={(event) => change(event.target.value)}
        onKeyDown={keyDown}
        aria-label={label}
        aria-keyshortcuts={shortcut}
        placeholder={label}
        enterKeyHint="search"
        autoComplete="off"
        spellCheck={false}
        className={cx(
          // A placeholder longer than the box ends in an ellipsis, not a letter cut in half.
          "h-tap w-full text-ellipsis pl-11 pr-12",
          fieldClass,
          // The browser's own clear button would be a second, smaller one.
          "[&::-webkit-search-cancel-button]:appearance-none",
        )}
      />
      {shortcut && query === "" && (
        <kbd
          aria-hidden="true"
          className="pointer-events-none absolute right-3 hidden h-6 min-w-6 place-items-center rounded-tight border border-line px-1.5 font-sans text-sm text-fg-muted pointer-fine:grid"
        >
          {shortcut}
        </kbd>
      )}
      {query !== "" && (
        <button
          type="button"
          aria-label="Clear search"
          onClick={clear}
          className={cx("absolute right-0 flex size-tap items-center justify-center rounded-button text-fg-muted hover:text-fg", focusButton)}
        >
          <CloseIcon />
        </button>
      )}
    </div>
  );
}
