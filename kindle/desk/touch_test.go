package main

import (
	"testing"
	"time"
)

// touch events as the Kindle's touchscreen sends them (multi-touch, slots)
type touchScript struct {
	t    *touchTracker
	now  time.Time
	taps []Tap
}

func (s *touchScript) ev(typ, code uint16, val int32) {
	if tap, ok := s.t.feed(inputEvent{typ, code, val}, s.now); ok {
		s.taps = append(s.taps, tap)
	}
}

func (s *touchScript) syn() { s.ev(evSyn, 0, 0) }

// down puts a finger in slot at (x, y); sendPos false: the driver leaves out unchanged coordinates
func (s *touchScript) down(slot, id, x, y int32, sendPos bool) {
	s.ev(evAbs, absMTSlot, slot)
	s.ev(evAbs, absMTTrack, id)
	if sendPos {
		s.ev(evAbs, absMTX, x)
		s.ev(evAbs, absMTY, y)
	}
	s.ev(evKey, btnTouch, 1)
	s.syn()
}

func (s *touchScript) move(slot, x, y int32) {
	s.ev(evAbs, absMTSlot, slot)
	s.ev(evAbs, absMTX, x)
	s.ev(evAbs, absMTY, y)
	s.syn()
}

func (s *touchScript) up(slot int32) {
	s.ev(evAbs, absMTSlot, slot)
	s.ev(evAbs, absMTTrack, -1)
	s.ev(evKey, btnTouch, 0)
	s.syn()
}

func newScript() *touchScript {
	a := absinfo{Min: 0, Max: int32(PW - 1)}
	b := absinfo{Min: 0, Max: int32(PH - 1)}
	tr := newTouchTracker(a, b)
	tr.mt = true
	return &touchScript{t: tr, now: time.Unix(0, 0)}
}

func TestTouchFollowsTheRightSlot(t *testing.T) {
	s := newScript()
	// a swipe in slot 0 that ends over an app tile
	s.down(0, 1, 600, 500, true)
	s.move(0, 200, 500)
	s.up(0)
	// the next swipe lands in slot 1 (newer Kindles do this on quick touches)
	s.down(1, 2, 650, 300, true)
	s.now = s.now.Add(900 * time.Millisecond)
	s.move(1, 250, 300)
	s.up(1)
	if len(s.taps) != 2 {
		t.Fatalf("got %d taps, want 2", len(s.taps))
	}
	if tp := s.taps[1]; tp.X != 650 || tp.Y != 300 || tp.UpX != 250 || tp.UpY != 300 {
		t.Fatalf("slot 1 swipe read as %+v (it must not reuse the last touch's position)", tp)
	}
}

func TestTouchSameSpotAgain(t *testing.T) {
	s := newScript()
	s.down(0, 1, 400, 400, true)
	s.up(0)
	s.down(0, 2, 400, 400, false) // same spot: the driver doesn't send x, y again
	s.up(0)
	if len(s.taps) != 2 || s.taps[1].X != 400 || s.taps[1].Y != 400 {
		t.Fatalf("taps %+v", s.taps)
	}
}

func TestTouchTwoFingers(t *testing.T) {
	s := newScript()
	s.down(0, 1, 300, 300, true)
	s.down(1, 2, 500, 300, true) // a second finger
	s.move(0, 100, 300)
	s.up(0)
	s.up(1)
	if len(s.taps) != 1 || s.taps[0].Fingers != 2 || s.taps[0].UpX != 100 {
		t.Fatalf("taps %+v", s.taps)
	}
}

func TestTouchIgnoresPlainXYOnLift(t *testing.T) {
	s := newScript()
	s.down(0, 1, 300, 300, true)
	s.ev(evAbs, absX, 900) // another finger's plain position, sent with the lift
	s.ev(evAbs, absY, 100)
	s.up(0)
	if len(s.taps) != 1 || s.taps[0].UpX != 300 || s.taps[0].UpY != 300 {
		t.Fatalf("taps %+v", s.taps)
	}
}

func TestTouchDroppedEventsNoTap(t *testing.T) {
	s := newScript()
	// a swipe whose movement the kernel dropped while the screen redrew
	s.down(0, 1, 600, 500, true)
	s.ev(evSyn, synDropped, 0)
	s.ev(evAbs, absMTX, 300) // half a frame after the drop: ignored
	s.syn()
	s.now = s.now.Add(900 * time.Millisecond)
	s.up(0)
	if len(s.taps) != 0 {
		t.Fatalf("a touch with dropped events became %+v", s.taps)
	}
	// the next touch is fine
	s.down(0, 2, 400, 400, true)
	s.up(0)
	if len(s.taps) != 1 || s.taps[0].X != 400 {
		t.Fatalf("taps after the drop %+v", s.taps)
	}
}
