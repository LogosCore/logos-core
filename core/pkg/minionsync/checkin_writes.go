package minionsync

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

// Every message of a minion is a check-in (its last seen, its address, when
// it turns late): a busy one (a tunnel's, a media stream's, a delegate's,
// tens a second) wrote its session that often. A check-in that changes
// nothing but the time goes unwritten for checkInWriteEvery; the next one
// written counts the messages left out (the address's count). What changes
// anything else (a schedule said, another address, another path, the
// session archived or purge-bound) is written at once. Core is one
// instance: what is left unwritten lives here (docs: architecture, One core
// instance).

// checkInWriteEvery is how long a busy session's check-ins go unwritten at
// most: its last seen and late time move by that much at most.
const checkInWriteEvery = 5 * time.Second

// checkInWrites are the sessions' last check-ins written.
type checkInWrites struct {
	mu    sync.Mutex
	last  map[uuid.UUID]checkInWritten
	swept time.Time
}

// checkInWritten is a check-in written, and the messages since that were
// not.
type checkInWritten struct {
	at      time.Time
	peer    string
	untimed bool
	via     string
	left    int
}

func newCheckInWrites() *checkInWrites {
	return &checkInWrites{last: map[uuid.UUID]checkInWritten{}}
}

// due reports whether c, a check-in of session at c.At, is written: true
// sets c.Count to the messages it records, false counts it as left out.
func (w *checkInWrites) due(session *models.MinionSession, c *repository.MinionSessionCheckIn) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if c.At.Sub(w.swept) > time.Minute {
		for id, l := range w.last {
			if c.At.Sub(l.at) > checkInWriteEvery {
				delete(w.last, id)
			}
		}
		w.swept = c.At
	}
	via := viaKey(c)
	l, ok := w.last[session.SessionID]
	same := ok && c.At.Sub(l.at) < checkInWriteEvery && !c.At.Before(l.at) && c.Sleep == nil && c.Peer == l.peer &&
		c.Untimed == l.untimed && via == l.via && session.PurgeAt == nil && !session.Archived
	if same {
		l.left++
		w.last[session.SessionID] = l
		return false
	}
	if ok {
		c.Count = 1 + l.left
	}
	w.last[session.SessionID] = checkInWritten{at: c.At, peer: c.Peer, untimed: c.Untimed, via: via}
	return true
}

// recent reports whether session's check-in was written within d of now: a
// connection's keepalive need not write it again.
func (w *checkInWrites) recent(session uuid.UUID, now time.Time, d time.Duration) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	l, ok := w.last[session]
	return ok && now.Sub(l.at) < d
}

// forget drops what is kept of session: its next check-in is written.
func (w *checkInWrites) forget(session uuid.UUID) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.last, session)
}

// viaKey is the path a check-in says, as text to compare ("" for none said).
func viaKey(c *repository.MinionSessionCheckIn) string {
	if !c.Path {
		return ""
	}
	return fmt.Sprintf("path %v", c.Via)
}
