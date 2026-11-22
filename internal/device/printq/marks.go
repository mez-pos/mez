package printq

import (
	"time"
	_ "time/tzdata" // the venue's zone on a machine with no zone database of its own

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/device/escpos"
	"github.com/mez-pos/mez/internal/domain/printjob"
)

// What a job says of itself as it prints (EK-7, ADR-591). Its bytes are
// fixed when it is queued (ADR-080); what they cannot know is added at the
// send: that a kitchen ticket is late, or that a job may have printed
// before.

// lateAfter is how long after it was queued a kitchen ticket prints before
// it says so under its head. A send takes a moment and its first retries
// seconds, so two minutes is a printer that was off, not one that was slow.
const lateAfter = 2 * time.Minute

// printable is what a job prints now: its bytes as queued, a kitchen
// ticket printed lateAfter or more after it was queued with "LATE: SENT
// 13:05, PRINTED 13:21" laid where its head ends, and one that may have
// printed already (put back after a stop or a stuck send) headed REPEAT,
// unless it puts nothing on paper (a drawer's kick alone).
func (q *Queue) printable(job gen.DuePrintJobsRow) []byte {
	data := job.Payload
	columns := int(job.LineColumns)
	now := q.clock.Now()
	if end := int(job.HeadEnd.Int64); job.HeadEnd.Valid && end > 0 && end <= len(data) && now.Sub(job.CreatedAt) >= lateAfter {
		zone := q.zone(job.Timezone)
		late := escpos.LateMark(job.CreatedAt.In(zone), now.In(zone), columns)
		data = append(append(append(make([]byte, 0, len(data)+len(late)), data[:end]...), late...), data[end:]...)
	}
	if job.MaybePrinted != 0 && escpos.PrintsPaper(job.Payload) {
		banner := escpos.RepeatBanner(job.Kind == string(printjob.Kitchen), columns)
		data = append(append(make([]byte, 0, len(banner)+len(data)), banner...), data...)
	}
	return data
}

// zone is the venue's time zone by its name, read once; one the zone
// database does not know is UTC, as no ticket goes unprinted for its words.
func (q *Queue) zone(name string) *time.Location {
	q.mu.Lock()
	defer q.mu.Unlock()
	if loc, ok := q.zones[name]; ok {
		return loc
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		q.log.Warn("print queue: a venue's time zone is not known; the late line says UTC", "zone", name, "error", err)
		loc = time.UTC
	}
	q.zones[name] = loc
	return loc
}
