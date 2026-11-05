package report

import "time"

// WeekBefore is the same time of day on the same weekday a week before at,
// by the venue's wall clock: where today so far is compared with last
// week (Phase 19 Task 17b, ADR-471). On a daylight-saving week the clock
// decides it, not the hours between, as the clock decides the trading day:
// 2:05 PM is set beside 2:05 PM.
func WeekBefore(at time.Time, loc *time.Location) time.Time {
	return at.In(loc).AddDate(0, 0, -7).UTC()
}
