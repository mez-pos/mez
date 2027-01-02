import { describe, expect, it } from "vitest";
import { senderNames } from "./sender-names";

describe("who sent a ticket, as its card says it (KDS-53, ADR-767)", () => {
  const cases: readonly { name: string; staff: readonly (string | undefined)[]; want: Readonly<Record<string, string>> }[] = [
    { name: "a first name", staff: ["Kabir Khan", "Meera Iyer"], want: { "Kabir Khan": "Kabir", "Meera Iyer": "Meera" } },
    { name: "one name alone", staff: ["Meera"], want: { Meera: "Meera" } },
    { name: "the same person on ten tickets is one", staff: ["Kabir Khan", "Kabir Khan"], want: { "Kabir Khan": "Kabir" } },
    { name: "two with one first name take their initial", staff: ["Kabir Khan", "Kabir Rao"], want: { "Kabir Khan": "Kabir K", "Kabir Rao": "Kabir R" } },
    { name: "whatever its capitals", staff: ["kabir khan", "Kabir Rao"], want: { "kabir khan": "kabir K", "Kabir Rao": "Kabir R" } },
    { name: "one of the two with no other name", staff: ["Kabir", "Kabir Rao"], want: { Kabir: "Kabir", "Kabir Rao": "Kabir R" } },
    {
      name: "the initial the same too: whole names",
      staff: ["Kabir Khan", "Kabir Kapoor"],
      want: { "Kabir Khan": "Kabir Khan", "Kabir Kapoor": "Kabir Kapoor" },
    },
    {
      name: "three, two of them alike",
      staff: ["Asha Rao", "Asha Roy", "Asha Nair"],
      want: { "Asha Rao": "Asha Rao", "Asha Roy": "Asha Roy", "Asha Nair": "Asha N" },
    },
    { name: "an initial set first, as in the south", staff: ["K. Ramesh", "S Priya"], want: { "K. Ramesh": "Ramesh", "S Priya": "Priya" } },
    { name: "two of those", staff: ["K. Ramesh", "S. Ramesh"], want: { "K. Ramesh": "Ramesh K", "S. Ramesh": "Ramesh S" } },
    { name: "a middle name is passed over", staff: ["Mary Ann D'Souza", "Mary Pinto"], want: { "Mary Ann D'Souza": "Mary D", "Mary Pinto": "Mary P" } },
    { name: "another script, its marks kept with their letter", staff: ["कबीर खान", "कबीर राव"], want: { "कबीर खान": "कबीर खा", "कबीर राव": "कबीर रा" } },
    { name: "an initial in another script, which has its vowel sign", staff: ["கே. ரமேஷ்", "के. रमेश"], want: { "கே. ரமேஷ்": "ரமேஷ்", "के. रमेश": "रमेश" } },
    {
      name: "a title, or a name written short",
      staff: ["Md. Irfan", "Mohd Salim", "Dr Asha Rao"],
      want: { "Md. Irfan": "Irfan", "Mohd Salim": "Salim", "Dr Asha Rao": "Asha" },
    },
    { name: "nothing but a title", staff: ["Md"], want: { Md: "Md" } },
    { name: "nothing but initials", staff: ["A. K."], want: { "A. K.": "A. K." } },
    { name: "spaces to spare", staff: ["  Kabir   Khan "], want: { "  Kabir   Khan ": "Kabir" } },
    { name: "a guest's phone: nobody", staff: [undefined, ""], want: {} },
  ];
  it.each(cases)("$name", ({ staff, want }) => {
    expect(Object.fromEntries(senderNames(staff.map((sent_by) => (sent_by === undefined ? {} : { sent_by }))))).toEqual(want);
  });
});
