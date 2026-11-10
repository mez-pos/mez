// A modal holding one form: Cancel and Save in the footer, Enter saves, and a
// refusal that belongs to no one field above the fields. The back office's
// form modals are built on it, so they all save and refuse alike.

import { useEffect, useRef, type ReactNode } from "react";
import { Button, Modal } from "../../shared/ui";

export interface FormModalProps {
  title: string;
  size?: "sm" | "md";
  busy: boolean;
  /** Checks and saves the form. Not called again while busy. */
  onSave: () => void;
  onClose: () => void;
  /** The refusal that belongs to no one field, shown above them all. */
  refusal?: string | null;
  /** The save button's words, when "Save" is not what it does. */
  saveLabel?: string;
  /**
   * How many times Save has been refused, for a form that counts them: each
   * refusal takes the focus to the first field it names, or to the words
   * over the fields, so it is read and not only drawn (BO-25).
   */
  refusals?: number;
  children: ReactNode;
}

export function FormModal({ title, size = "sm", busy, onSave, onClose, refusal, saveLabel = "Save", refusals = 0, children }: FormModalProps) {
  const form = useRef<HTMLFormElement>(null);
  // At a desk it opens on its first field to type in, unless one asked for
  // the focus: showModal() gave it to the close X (BO-46). Not under a
  // finger, where a field focused raises the keyboard over the form before
  // it is read. After the dialog's own effect, which runs first, being its
  // child's.
  useEffect(() => {
    const here = form.current;
    if (!here || here.contains(document.activeElement) || !window.matchMedia("(pointer: fine)").matches) return;
    here
      .querySelector<HTMLElement>(
        "input:not([type=hidden],[type=checkbox],[type=radio],[type=file],[type=range],[readonly]):not(:disabled), select:not(:disabled), textarea:not([readonly]):not(:disabled)",
      )
      ?.focus();
  }, []);
  useEffect(() => {
    if (refusals === 0) return;
    const at = form.current?.querySelector<HTMLElement>("[aria-invalid='true']") ?? form.current?.querySelector<HTMLElement>("[data-refusal]");
    at?.focus();
  }, [refusals]);
  return (
    <Modal
      open
      onClose={onClose}
      title={title}
      size={size}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancel
          </Button>
          <Button variant="primary" disabled={busy} onClick={onSave}>
            {busy ? "Saving" : saveLabel}
          </Button>
        </>
      }
    >
      {/* The server checks every field and says which; the browser's own
          bubbles would say it differently, in the browser's language. */}
      <form
        ref={form}
        className="flex flex-col gap-5"
        noValidate
        onSubmit={(e) => {
          e.preventDefault();
          if (!busy) onSave();
        }}
      >
        {refusal && (
          <p role="alert" data-refusal tabIndex={-1} className="text-base text-danger outline-none">
            {refusal}
          </p>
        )}
        {children}
        {/* Save sits in the footer, outside the form. Without a submit
            button of its own, a form of two or more fields ignores Enter. */}
        <button type="submit" hidden />
      </form>
    </Modal>
  );
}
