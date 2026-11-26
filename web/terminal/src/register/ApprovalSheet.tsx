// A manager's approval for a void, a comp, a discount, a refund, a reprint or
// a tip (Task 4). Two steps in one sheet: first what is being done and why
// (the caller's content), then who approves it and their PIN: only those
// whose role gives the approval are listed, and nobody is chosen for them
// (ADR-570). The server checks that person's PIN and permission; the
// cashier's own session is not enough (ADR-072).

import { useEffect, useLayoutEffect, useRef, useState, type ReactNode } from "react";
import { isUnreachable } from "../../../shared/api";
import type { Override, Permission, StaffResponse } from "../../../shared/api-types";
import { minPin, PinDots } from "../../../shared/screens/PinDots";
import { applyPinKey, Button, Modal, NumPad, Sheet, type NumKey } from "../../../shared/ui";
import { keyFromKeyboard } from "../../../shared/ui/numpad-keys";
import { cx } from "../../../shared/ui/cx";
import { approvalFailure } from "./order-messages";
import { useApprovers } from "./use-approvals";
import { focusButton } from "../../../shared/ui/focus";

interface ApprovalSheetProps {
  title: string;
  /** What the approval gives: the sheet lists only those who hold it. */
  permission: Permission;
  /** "Void", "Comp", "Apply discount": the last button. */
  action: ReactNode;
  /** The first step: the reason, and for a discount its size. */
  children: ReactNode;
  /** Whether the first step is complete. */
  ready: boolean;
  /** What stops the first step, in words, or null. */
  problem?: string | null;
  /** Sends it with the approval; rejects when the server refuses. */
  onSubmit: (approval: Override) => Promise<void>;
  onClose: () => void;
  /** Tone of the last button: a void is danger, the rest are the accent. */
  danger?: boolean;
  /** Drawn in the middle of the screen, as D09 draws the refund, with a mark over its title. */
  modal?: { icon: ReactNode };
}

export function ApprovalSheet({ title, permission, action, children, ready, problem, onSubmit, onClose, danger, modal }: ApprovalSheetProps) {
  const [step, setStep] = useState<"what" | "who">("what");
  const [approver, setApprover] = useState<StaffResponse | null>(null);
  const [pin, setPin] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const submit = async () => {
    if (!approver) return;
    setBusy(true);
    setError(null);
    try {
      await onSubmit({ authorised_by: approver.id, pin });
      onClose();
    } catch (err) {
      setError(approvalFailure(err, approver.name));
      // A refusal needs the PIN again; a server not reached keeps it for the retry.
      if (!isUnreachable(err)) setPin("");
      setBusy(false);
    }
  };

  // A keyboard types the PIN wherever the focus is, as the sign-in screen
  // does, and Enter approves: the pad's own listener heard only a focused
  // pad, which a tap on the approver's name is not.
  useEffect(() => {
    if (step !== "who" || !approver) return;
    const onKey = (event: globalThis.KeyboardEvent) => {
      if (event.defaultPrevented || event.target instanceof HTMLInputElement || busy) return;
      if (event.key === "Enter") {
        if (pin.length < minPin) return;
        event.preventDefault();
        void submit();
        return;
      }
      const k = keyFromKeyboard(event.key);
      if (k) {
        event.preventDefault();
        setPin((p) => applyPinKey(p, k));
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- submit is rebuilt each render; the state it reads is listed
  }, [step, approver, pin, busy]);

  const footer =
    step === "what" ? (
      <div className="flex flex-col gap-2">
        <p className="min-h-6 text-sm text-fg-muted" role="status">
          {problem}
        </p>
        <div className="flex gap-tap-gap">
          {modal && (
            <Button size="charge" className="flex-1" onClick={onClose}>
              Cancel
            </Button>
          )}
          <Button variant="primary" size="charge" className="flex-1" disabled={!ready} onClick={() => setStep("who")}>
            Continue to approval
          </Button>
        </div>
      </div>
    ) : (
      <div className="flex flex-col gap-2">
        <p className="min-h-6 text-sm text-danger" role="status">
          {error}
        </p>
        <div className="flex gap-tap-gap">
          <Button className="shrink-0" onClick={() => setStep("what")} disabled={busy}>
            Back
          </Button>
          {/* The action says what is approved, "Apply 10% discount, ₹107.00 off": it wraps, and Back stays whole (Task 46). */}
          <Button
            variant={danger ? "danger" : "primary"}
            size="charge"
            className="min-w-0 flex-1"
            disabled={!approver || pin.length < minPin || busy}
            onClick={() => void submit()}
          >
            <span className="whitespace-normal text-balance py-1 text-center leading-tight">{action}</span>
          </Button>
        </div>
      </div>
    );

  const body =
    step === "what" ? (
      children
    ) : (
      <Approver
        permission={permission}
        approver={approver}
        onChoose={(s) => {
          setApprover(s);
          setPin("");
          setError(null);
        }}
        pin={pin}
        // Functional: taps quicker than a render must each count.
        onKey={(k) => setPin((p) => applyPinKey(p, k))}
        disabled={busy}
      />
    );
  // The sheet's body scrolls, and each step takes the other's place in it:
  // begun at the top, before it is drawn, so the approval's question and
  // names are first and Back finds the reason where it starts (TBS-21).
  const stepTop = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    stepTop.current?.parentElement?.scrollTo({ top: 0 });
  }, [step]);
  const stepped = <div ref={stepTop}>{body}</div>;

  if (modal) {
    return (
      <Modal open onClose={onClose} title={title} size="lg" icon={modal.icon} footer={<div className="w-full">{footer}</div>}>
        {stepped}
      </Modal>
    );
  }
  return (
    // A reason, then who approves and their PIN: never lost to a stray tap (TECH-9).
    <Sheet open onClose={onClose} title={title} footer={footer} holdsForm>
      {stepped}
    </Sheet>
  );
}

interface ApproverProps {
  permission: Permission;
  approver: StaffResponse | null;
  onChoose: (staff: StaffResponse) => void;
  pin: string;
  onKey: (key: NumKey) => void;
  disabled: boolean;
}

function Approver({ permission, approver, onChoose, pin, onKey, disabled }: ApproverProps) {
  // Only those who may give this approval, and nobody chosen for them: the
  // person asking is not offered, and the one approving taps their own name
  // (ET-8, TILL-26, ADR-570).
  const staff = useApprovers(permission);
  const pad = useRef<HTMLDivElement>(null);

  const choose = (s: StaffResponse) => {
    onChoose(s);
    // With many who may, the pad can start below the fold: brought into sight once someone is chosen.
    pad.current?.scrollIntoView({ block: "nearest" });
  };

  return (
    <div className="flex flex-col gap-4">
      <p className="text-base text-fg-2">Who is approving this?</p>
      {staff.isPending && <p className="text-sm text-fg-muted">Loading who may approve</p>}
      {staff.isError && (
        <div className="flex items-center justify-between gap-3">
          <p className="text-sm text-danger">Can't load who may approve. Check the connection.</p>
          <Button onClick={() => void staff.refetch()}>Try again</Button>
        </div>
      )}
      {/* Said once the list is read now, not from a list kept from before a role changed. */}
      {staff.data?.length === 0 && !staff.isFetching && (
        <p role="alert" className="text-sm text-danger">
          Nobody here may approve this. The owner gives a role the permission in the back office.
        </p>
      )}
      <ul className="grid grid-cols-2 gap-tap-gap">
        {staff.data?.map((s) => (
          <li key={s.id}>
            <button
              type="button"
              aria-pressed={approver?.id === s.id}
              onClick={() => choose(s)}
              className={cx(
                "min-h-tap w-full rounded border px-4 text-left text-base",
                focusButton,
                approver?.id === s.id ? "border-accent bg-selected font-semibold text-accent-text" : "border-line bg-raised text-fg-2",
              )}
            >
              {s.name}
            </button>
          </li>
        ))}
      </ul>
      <div>
        <p className="text-sm text-fg-muted">{approver ? `${approver.name}'s PIN` : "Choose who is approving"}</p>
        <PinDots length={pin.length} />
      </div>
      <div ref={pad}>
        <NumPad layout="pin" label="Approval PIN" disabled={!approver || disabled} onKey={onKey} />
      </div>
    </div>
  );
}
