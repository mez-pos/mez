// Gallery, part three: the toggle, Switch, the fields, selection against
// focus, and the type scale with the daily number (Phase 19 Task 2b).

import { useState } from "react";
import { Section } from "./Section";
import { fieldClass, focusButton, inputClass, pillClass, selectedRing, Switch } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";

const views = ["All items", "Popular", "Coffee", "Breakfast"];

function Toggles() {
  const [view, setView] = useState(views[0]);
  return (
    <div className="flex flex-col gap-3">
      {(["md", "tap"] as const).map((size) => (
        <div key={size} role="group" aria-label={`Views, ${size}`} className="flex flex-wrap gap-tap-gap">
          {views.map((v) => (
            <button key={v} type="button" aria-pressed={v === view} className={pillClass(v === view, { size })} onClick={() => setView(v)}>
              {v}
            </button>
          ))}
        </div>
      ))}
    </div>
  );
}

function Switches() {
  const [sound, setSound] = useState(true);
  const [skip, setSkip] = useState(false);
  return (
    <div className="flex max-w-sm flex-col gap-1">
      <Switch label="Sound" on={sound} onChange={setSound} />
      <Switch label="Skip preparing" on={skip} onChange={setSkip} layout="row" />
      <Switch label="Night (this device)" on={false} onChange={() => undefined} layout="row" disabled />
    </div>
  );
}

function Fields() {
  return (
    <div className="grid max-w-md gap-3">
      <input className={inputClass} placeholder="Name on the bill" aria-label="Name on the bill" />
      <input className={inputClass} defaultValue="98450 1234" aria-label="Phone, refused" aria-invalid="true" />
      <input className={inputClass} defaultValue="Corner Cafe" aria-label="Venue, read only" disabled />
      <select className={inputClass} aria-label="Course" defaultValue="mains">
        <option value="starters">Starters</option>
        <option value="mains">Mains</option>
        <option value="dessert">Dessert</option>
      </select>
      <textarea className={cx(fieldClass, "min-h-24 w-full px-4 py-3")} placeholder="Note for the kitchen" aria-label="Note for the kitchen" />
    </div>
  );
}

// A chosen thing is an ink ring inside its edge; focus is the ring outside it.
// Tab onto the second tile to see both at once.
function Selection() {
  return (
    <div className="flex flex-wrap gap-tap-gap">
      {["Regular", "Large", "Oat milk"].map((option, i) => (
        <button
          key={option}
          type="button"
          aria-pressed={i === 1}
          className={cx("min-h-tap rounded border border-line bg-raised px-5 text-base font-semibold text-fg", focusButton, i === 1 && selectedRing)}
        >
          {option}
        </button>
      ))}
    </div>
  );
}

const scale = [
  ["text-meta", "Section label", "font-semibold uppercase"],
  ["text-sm", "Regular · Dairy · Sent 1:34 PM", ""],
  ["text-base", "Filter coffee", "font-semibold"],
  ["text-lg", "Masala dosa", "font-semibold"],
  ["text-xl", "Section title", "font-title"],
  ["text-title", "Table 6", "font-title"],
  ["text-total", "₹880.00", "font-bold"],
] as const;

function Type() {
  return (
    <div className="flex flex-col gap-2">
      {scale.map(([size, sample, weight]) => (
        <p key={size} className="flex items-baseline gap-4">
          <span className="w-24 shrink-0 text-sm text-fg-3">{size}</span>
          <span className={cx(size, weight)}>{sample}</span>
        </p>
      ))}
      <p className="mt-2 flex items-baseline gap-4">
        <span className="w-24 shrink-0 text-sm text-fg-3">text-number</span>
        <span className="text-number font-bold">#0142</span>
        <span className="border-l border-line pl-4 text-title font-title">Table 6</span>
      </p>
    </div>
  );
}

export function PartThree() {
  return (
    <>
      <Section title="Toggle (pillClass)">
        <Toggles />
      </Section>
      <Section title="Switch">
        <Switches />
      </Section>
      <Section title="Fields">
        <Fields />
      </Section>
      <Section title="Selection and focus">
        <Selection />
      </Section>
      <Section title="Type, and the daily number">
        <Type />
      </Section>
    </>
  );
}
