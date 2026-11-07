// Text size and night for this till (Phase 19 Task 22a), from the profile's
// menu. A choice is kept on the device at once (till-prefs.ts) and seen at
// once: the screen behind the sheet is the preview, so there is nothing to
// save. It is the device's, for everyone who signs in on it, as the kitchen
// display's night is.
//
// Compact never takes a label, a sentence or a field below its floor
// (tokens.md, Floors): it makes titles, rows and totals smaller, and leaves
// a button's words where they are. The sentence under the sizes says so.

import { useId, useState } from "react";
import { browserStorage } from "../../../shared/auth/storage";
import { Sheet, Switch } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { radioGroup } from "../../../shared/ui/radio-group";
import { segmentClass, segmentTrack } from "../floor/segment";
import { paintTill, readTillPrefs, textSizeLabel, textSizes, writeTillPrefs, type TillPrefs } from "./till-prefs";

export function DisplaySheet({ onClose }: { onClose: () => void }) {
  const [prefs, setPrefs] = useState<Readonly<TillPrefs>>(() => readTillPrefs(browserStorage("local")));
  const sizesId = useId();
  const keep = (next: Readonly<TillPrefs>) => {
    setPrefs(next);
    writeTillPrefs(browserStorage("local"), next);
    paintTill(document, next);
  };

  return (
    <Sheet open onClose={onClose} title="Text size and night">
      <div className="flex flex-col gap-6">
        <p className="text-base text-pretty text-fg-2">Kept on this device, for everyone who signs in on it.</p>
        <div>
          <h3 id={sizesId} className="text-base font-semibold">
            Text size
          </h3>
          <div role="radiogroup" {...radioGroup} aria-labelledby={sizesId} className={cx("mt-2 flex", segmentTrack)}>
            {textSizes.map((size) => (
              <button
                key={size}
                type="button"
                role="radio"
                aria-checked={size === prefs.textSize}
                onClick={() => keep({ ...prefs, textSize: size })}
                className={cx(segmentClass(size === prefs.textSize), "flex-1")}
              >
                {textSizeLabel[size]}
              </button>
            ))}
          </div>
          <p className="mt-2 text-sm text-fg-3">Compact makes titles, rows and totals smaller; Large makes every word larger. Buttons keep their size.</p>
        </div>
        <div>
          <Switch layout="row" label={<span className="font-semibold">Night</span>} on={prefs.night} onChange={(night) => keep({ ...prefs, night })} />
          <p className="text-sm text-fg-3">Light words on a dark ground, for a dim room.</p>
        </div>
      </div>
    </Sheet>
  );
}
