import { describe, expect, it } from "vitest";
import type { AddLine, LineResponse, NoteResponse } from "../../../shared/api-types";
import { sameLine } from "./same-line";

const inr = (minor: number) => ({ minor, currency: "INR" });
const oat = { modifier_id: 3, name: "Oat milk", price: inr(4000) };
const large = { modifier_id: 7, name: "Large", price: inr(3000) };

const line = (id: number, extra: Partial<LineResponse> = {}): LineResponse => ({
  id,
  item_id: 1,
  name: "Flat white",
  qty: 1,
  unit_price: inr(18000),
  modifiers: [oat, large],
  course: 1,
  station: "bar",
  status: "active",
  course_fired: false,
  sent: false,
  done: false,
  gross: inr(25000),
  discount: inr(0),
  tax: inr(0),
  due: inr(25000),
  credited_qty: 0,
  credited: inr(0),
  ...extra,
});

const tap = (extra: Partial<AddLine> = {}): AddLine => ({
  item_id: 1,
  name: "Flat white",
  qty: 1,
  unit_price: inr(18000),
  modifiers: [large, oat],
  course: 1,
  station: "bar",
  tax_rate: 500,
  ...extra,
});

const none: NoteResponse[] = [];

describe("the same dish with an allergy (ET-13)", () => {
  const nut = { modifier_id: 9, name: "Nut allergy", price: inr(0) };
  it("raises its line when the till's choices carry the kind the server rang, and not otherwise", () => {
    const rung = line(5, { modifiers: [oat, { ...nut, kind: "allergy" }] });
    expect(sameLine([rung], none, tap({ modifiers: [oat, { ...nut, kind: "allergy" }] }))).toBe(rung);
    // A dish without the allergy is another line, whatever else it shares.
    expect(sameLine([rung], none, tap({ modifiers: [oat] }))).toBeNull();
  });
});

// The same dish tapped again raises its line (ET-5, ADR-574).
describe("sameLine", () => {
  it("finds the unsent line of the same dish, choices in any order", () => {
    expect(sameLine([line(2)], none, tap())?.id).toBe(2);
  });

  it("takes the last such line when there are two", () => {
    expect(sameLine([line(2), line(5)], none, tap())?.id).toBe(5);
  });

  const differs: [string, LineResponse[], NoteResponse[], AddLine][] = [
    ["nothing on the order", [], none, tap()],
    ["another dish", [line(2, { item_id: 9 })], none, tap()],
    ["sent to the kitchen", [line(2, { sent: true })], none, tap()],
    ["its course fired", [line(2, { course_fired: true })], none, tap()],
    ["voided", [line(2, { status: "voided" })], none, tap()],
    ["comped", [line(2, { status: "comped" })], none, tap()],
    ["other choices", [line(2, { modifiers: [oat] })], none, tap()],
    ["a choice at another price", [line(2, { modifiers: [{ ...oat, price: inr(5000) }, large] })], none, tap()],
    ["the same choice twice against once", [line(2, { modifiers: [oat, oat, large] })], none, tap()],
    ["another course", [line(2, { course: 2 })], none, tap()],
    ["another price", [line(2, { unit_price: inr(20000) })], none, tap()],
    ["a discount of its own", [line(2, { discount: inr(1000) })], none, tap()],
    ["a note of its own", [line(2)], [{ seq: 4, scope: "line", line_id: 2, text: "extra hot" }], tap()],
    ["part credited", [line(2, { credited_qty: 1 })], none, tap()],
  ];
  for (const [name, lines, notes, command] of differs) {
    it(`rings a new line when the one there is ${name}`, () => {
      expect(sameLine(lines, notes, command)).toBeNull();
    });
  }

  it("is not kept from a line by another line's note, or the order's", () => {
    const notes: NoteResponse[] = [
      { seq: 4, scope: "line", line_id: 9, text: "extra hot" },
      { seq: 5, scope: "order", text: "birthday" },
    ];
    expect(sameLine([line(2)], notes, tap())?.id).toBe(2);
  });

  it("treats no course and course 0 alike", () => {
    // The server leaves out a course of 0 and no choices.
    const { course: _course, modifiers: _modifiers, ...bare } = line(2);
    expect(sameLine([bare], none, tap({ course: 0, modifiers: [] }))?.id).toBe(2);
  });
});

describe("the same dish and its packing (ADR-627)", () => {
  // A takeaway's line answers the packing in its price; a table's answers none.
  const packed = line(1, { modifiers: [], unit_price: inr(12000), packing: inr(1000), gross: inr(13000), due: inr(13000) });
  const eatIn = line(1, { modifiers: [], unit_price: inr(12000), gross: inr(12000), due: inr(12000) });
  const ring = (extra: Partial<AddLine> = {}) => tap({ modifiers: [], unit_price: inr(12000), ...extra });

  it("raises a takeaway's line rung at the same packing", () => {
    expect(sameLine([packed], none, ring({ packing: inr(1000) }))?.id).toBe(1);
  });

  it("rings a line of its own once the menu's packing has changed", () => {
    expect(sameLine([packed], none, ring({ packing: inr(2000) }))).toBeNull();
    // The dish lost its packing, or gained one, since the line was rung.
    expect(sameLine([packed], none, ring())).toBeNull();
    expect(sameLine([line(1, { modifiers: [], unit_price: inr(12000) })], none, ring({ packing: inr(1000) }))).toBeNull();
  });

  it("raises a table's line as ever: neither has a packing in its price", () => {
    expect(sameLine([eatIn], none, ring())?.id).toBe(1);
  });

  it("does not join a packing in another currency", () => {
    expect(sameLine([packed], none, ring({ packing: { minor: 1000, currency: "USD" } }))).toBeNull();
  });
});
