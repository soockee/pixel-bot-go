package fishing

import (
	"image"
	"time"
)

// Outcome is how a cast ended, as Bobber Marker reports it.
type Outcome uint8

// The outcomes, by the green Bobber Marker gives the signal's last block.
const (
	OutcomeNone      Outcome = 0
	OutcomeCaught    Outcome = 64  // the fishing loot opened
	OutcomeGotAway   Outcome = 128 // "Your fish got away!": reeled on a bite, the skill was too low
	OutcomeNotHooked Outcome = 192 // "No fish are hooked": reeled with nothing on the hook, a false bite
)

func (o Outcome) String() string {
	switch o {
	case OutcomeCaught:
		return "caught"
	case OutcomeGotAway:
		return "got_away"
	case OutcomeNotHooked:
		return "not_hooked"
	}
	return "none"
}

// OutcomeSignalArea is where Bobber Marker shows how the last cast ended, in
// the game window's client area: under the in-world blocks.
var OutcomeSignalArea = image.Rect(8, 24, 32, 30)

// The blue of the signal's last block: 77, or eatingBlue while the character
// eats buff food and is not yet Well Fed.
const eatingBlue = 154

// readOutcome reads a capture of OutcomeSignalArea: yellow, cyan and yellow
// blocks, then a block whose red counts outcomes (0 before the first), whose
// green is the outcome and whose blue says whether the character eats. It
// reports false when the blocks are not there.
func readOutcome(img *image.RGBA) (seq uint8, o Outcome, eating, ok bool) {
	if img == nil || img.Bounds().Dx() < 24 || img.Bounds().Dy() < 6 {
		return 0, OutcomeNone, false, false
	}
	near := func(a, b uint8) bool { return max(a, b)-min(a, b) <= 24 }
	origin := img.Bounds().Min
	for i, rgb := range [3][3]uint8{{255, 255, 0}, {0, 255, 255}, {255, 255, 0}} {
		c := img.RGBAAt(origin.X+3+i*6, origin.Y+3)
		if !near(c.R, rgb[0]) || !near(c.G, rgb[1]) || !near(c.B, rgb[2]) {
			return 0, OutcomeNone, false, false
		}
	}
	data := img.RGBAAt(origin.X+21, origin.Y+3)
	eating = near(data.B, eatingBlue)
	if !eating && !near(data.B, 77) {
		return 0, OutcomeNone, false, false
	}
	if data.R == 0 {
		return 0, OutcomeNone, eating, true
	}
	for _, known := range []Outcome{OutcomeCaught, OutcomeGotAway, OutcomeNotHooked} {
		if near(data.G, uint8(known)) {
			return data.R, known, eating, true
		}
	}
	return 0, OutcomeNone, false, false
}

// outcomes turns successive readings into new outcomes: the first reading of
// a run is what an earlier run left, and each later change of the counter is
// one new outcome.
type outcomes struct {
	started bool
	last    uint8
}

func (w *outcomes) see(seq uint8, o Outcome, ok bool) Outcome {
	if !ok {
		seq = 0
	}
	first := !w.started
	w.started = true
	if first || seq == 0 || seq == w.last {
		if seq != 0 {
			w.last = seq
		}
		return OutcomeNone
	}
	w.last = seq
	return o
}

// pollOutcome reads Bobber Marker's outcome blocks four times a second and
// passes each reading to the FSM, which counts new outcomes and waits for them
// before it casts again, and waits while the character eats.
func (r *run) pollOutcome(window image.Rectangle) {
	now := time.Now()
	if now.Before(r.outcomePoll) {
		return
	}
	r.outcomePoll = now.Add(250 * time.Millisecond)
	e := r.engine
	if !e.fsm.deps.InFront() {
		return
	}
	area := OutcomeSignalArea.Add(window.Min)
	if !area.In(window) {
		return
	}
	frame, err := e.frames.Grab(area)
	if err != nil {
		return
	}
	seq, o, eating, ok := readOutcome(frame.Image)
	if o = r.outcomes.see(seq, o, ok); ok {
		e.fsm.EventOutcome(o)
		if eating != r.eating {
			r.eating = eating
			e.fsm.send(evtEating{on: eating})
		}
	}
	if o != OutcomeNone {
		e.logger.Info("fishing outcome", "outcome", o.String())
	}
}

// countOutcome counts how a cast ended. Safe from any goroutine.
func (f *FishingFSM) countOutcome(o Outcome) {
	switch o {
	case OutcomeCaught:
		f.stats.caught.Add(1)
	case OutcomeGotAway:
		f.stats.gotAway.Add(1)
	case OutcomeNotHooked:
		f.stats.notHooked.Add(1)
	}
}
