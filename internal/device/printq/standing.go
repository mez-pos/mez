package printq

// What the printers last said (EO-11, ADR-702). Health asks whether the
// venue prints, and must ask no printer and no database to answer: a
// printer that does not answer would hold the answer up, and a health
// check is asked because something already has. So the queue keeps, in
// memory, whether each printer took its last send this run, and health
// reads that. The words have a lock of their own, so health never waits
// behind q.mu, which Start holds across a write to the database.

// Standing is the printers' last word, all told.
type Standing string

const (
	// StandingOK is every printer sent to this run having taken its last
	// job: the bytes went, to the printer or to the spooler, without an
	// error. It is what a job's done means; a printer out of paper that
	// takes them says no more.
	StandingOK Standing = "ok"
	// StandingFailing is a printer whose last job did not go: it did not
	// answer, or answered and failed, or its outcome could not be
	// recorded, and its job waits to be tried again or for a person.
	StandingFailing Standing = "failing"
	// StandingUnknown is nothing sent to any printer since mez started.
	StandingUnknown Standing = "unknown"
)

// Standing is what the queue's printers last said. It reads the queue's
// own memory and nothing else, under the words' lock alone.
func (q *Queue) Standing() Standing {
	q.wordsMu.Lock()
	defer q.wordsMu.Unlock()
	if len(q.printed) == 0 {
		return StandingUnknown
	}
	for _, ok := range q.printed {
		if !ok {
			return StandingFailing
		}
	}
	return StandingOK
}

// Forget drops what a printer last said, once it is retired or given
// another address after the change commits: a word of where it was says
// nothing of it now. It speaks again when next sent to.
func (q *Queue) Forget(printerID int64) {
	q.wordsMu.Lock()
	defer q.wordsMu.Unlock()
	delete(q.printed, printerID)
}

// settled drops a word that a printer failed once a person has let go of
// the last of its jobs not printed: nothing waits on it now. One that
// took its last job is kept.
func (q *Queue) settled(printerID int64) {
	q.wordsMu.Lock()
	defer q.wordsMu.Unlock()
	if took, ok := q.printed[printerID]; ok && !took {
		delete(q.printed, printerID)
	}
}

// said notes a send's word of its printer. A job for a retired printer,
// failed for that, says nothing of a printer in service.
func (q *Queue) said(printerID int64, active, took bool) {
	q.wordsMu.Lock()
	defer q.wordsMu.Unlock()
	if !active {
		delete(q.printed, printerID)
		return
	}
	q.printed[printerID] = took
}
