package main

// A clock time said to a person at the terminal is written as every screen
// writes one (ADR-385, ADR-617): the twelve-hour clock, "3:04 PM", and a day
// before it as the back office writes one, "2 Jan 2006, 3:04 PM". A pairing
// code the back office says "runs out at 5:15 PM" was "expires 17:15 IST"
// here (ES-4). Paper keeps the 24-hour clock: a receipt, a kitchen ticket and
// the Z-report are another register (ADR-617).
const (
	clockLayout    = "3:04 PM"
	dateTimeLayout = "2 Jan 2006, 3:04 PM"
)
