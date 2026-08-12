package handler

import (
	"time"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/protocol"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

const (
	coveiroQuestStep = 0
)

// coveiroSecondsRemaining returns the duration shown by MSG_StartTime. Coveiro
// closes at every quarter-hour wall-clock mark.
func coveiroSecondsRemaining(now time.Time) int32 {
	minute := now.Minute()
	var until int
	switch {
	case minute < 15:
		until = 15 - minute
	case minute < 30:
		until = 30 - minute
	case minute < 45:
		until = 45 - minute
	default:
		until = 60 - minute
	}
	next := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), minute+until, 0, 0, now.Location())
	return int32(next.Sub(now).Seconds())
}

func isCoveiroCloseMinute(now time.Time) bool {
	return now.Minute()%15 == 0
}

func (d *Dispatcher) startCoveiroTimer(w *world.World, s *world.Session) {
	// MSG_StartTime's Parm is seconds. The maintained WYD.exe decrements it
	// directly in TMFieldScene::OnPacketStartTime; sending half-second ticks made
	// the 15-minute Coveiro window render as 30:00 on screen.
	seconds := coveiroSecondsRemaining(d.now())
	if e := w.Entity(s.Conn); e != nil && e.QuestExpiresAt > 0 {
		remaining := e.QuestExpiresAt - d.now().Unix()
		if remaining < 0 {
			remaining = 0
		}
		seconds = int32(remaining)
	}
	w.SendTo(s, protocol.Header{Type: protocol.MsgStartTime, ID: protocol.IDScene},
		protocol.EncodeStandardParm(seconds))
}

// tickCoveiroTimer closes the arena once per configured wall-clock minute. The
// minute stamp makes the check safe with a sub-second world pulse while still
// handling a tick that arrives a fraction after second zero.
func (d *Dispatcher) tickCoveiroTimer(w *world.World) {
	now := d.now()
	d.tickQuestRuntimeExpiry(w, now)
	coveiro := quest256Steps[coveiroQuestStep]
	arena := coveiro.area
	// Coveiro is the level-39 through level-115 room. Reaching 116 while
	// inside invalidates the admission and returns the character immediately.
	w.ForEachPlayer(func(s *world.Session, e *world.Entity) {
		if arena.contains(e.X, e.Y) && e.Level >= coveiro.maxLevel+1 {
			d.sendPlayerText(w, s, "Seu nivel excede o permitido para a Quest do Coveiro.")
			d.clearQuestRuntime(w, s, e)
			d.recall(w, s, e)
		}
	})
	if isCoveiroCloseMinute(now) {
		minuteStamp := now.Truncate(time.Minute)
		if !d.coveiroClosedAt.Equal(minuteStamp) {
			d.coveiroClosedAt = minuteStamp
			w.ForEachPlayer(func(s *world.Session, e *world.Entity) {
				if !arena.contains(e.X, e.Y) {
					return
				}
				// Recall uses LastCity, preserving whether the player last visited
				// Armia, Erion, Azran or another supported city.
				d.clearQuestRuntime(w, s, e)
				d.recall(w, s, e)
			})
		}
	}

	// The 7662 client can discard StartTime while it is applying the preceding
	// teleport scene. Re-sending the same absolute countdown on the following
	// one-second pulses makes the HUD reliable and also corrects client drift.
	w.ForEachPlayer(func(s *world.Session, e *world.Entity) {
		if arena.contains(e.X, e.Y) && e.QuestFlag == quest256Steps[coveiroQuestStep].flag {
			d.startCoveiroTimer(w, s)
		}
	})
}

// tickQuestRuntimeExpiry applies the uniform 15-minute admission cap to every
// timed quest room. The client countdown is presentation only; this deadline is
// the enforcement point and cannot be extended by a forged packet.
func (d *Dispatcher) tickQuestRuntimeExpiry(w *world.World, now time.Time) {
	nowUnix := now.Unix()
	w.ForEachPlayer(func(s *world.Session, e *world.Entity) {
		if e.QuestExpiresAt == 0 || e.QuestExpiresAt > nowUnix {
			return
		}
		d.sendPlayerText(w, s, "O tempo desta quest terminou.")
		d.clearQuestRuntime(w, s, e)
		d.recall(w, s, e)
	})
}
