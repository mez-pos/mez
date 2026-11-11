// The question a table's close asks when a dish on the bill waits for a
// course nobody fired (TILL-52, ADR-533): paid for, and never made. Send it
// and close, or Cancel to keep the bill open, to send it when it is asked
// for. The till's Next order and the waiter's Close table both ask it.

import type { LineResponse } from "../../../shared/api-types";
import { Confirm } from "../../../shared/ui";
import { useMenu } from "../../../shared/use-menu";
import { courseNamer } from "../register/rail-logic";
import { waitsWords } from "../register/send-logic";

interface WaitsAtCloseProps {
  /** waitsAtClose's dishes; empty when the server saw one this screen did not. */
  lines: readonly LineResponse[];
  onSend: () => void;
  onCancel: () => void;
}

export function WaitsAtClose({ lines, onSend, onCancel }: WaitsAtCloseProps) {
  const menu = useMenu();
  const words = waitsWords(lines, courseNamer(menu.data?.courses ?? []));
  return (
    <Confirm open onClose={onCancel} onConfirm={onSend} title={words.title} confirmLabel={words.confirm}>
      <p className="text-base">{words.body}</p>
    </Confirm>
  );
}
