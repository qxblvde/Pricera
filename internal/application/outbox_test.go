package application

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeOutbox struct {
	Queue
	attempts        int
	sendErr         error
	delay           time.Duration
	dead, completed bool
}

func (f *fakeOutbox) Claim(context.Context) (Envelope, error) {
	return Envelope{Attempts: f.attempts}, nil
}
func (f *fakeOutbox) Publish(context.Context, []byte) error    { return f.sendErr }
func (f *fakeOutbox) Complete(context.Context, Envelope) error { f.completed = true; return nil }
func (f *fakeOutbox) Fail(_ context.Context, _ Envelope, _ string, delay time.Duration, dead bool) error {
	f.delay, f.dead = delay, dead
	return nil
}
func TestDispatch(t *testing.T) {
	for _, tc := range []struct {
		attempts int
		delay    time.Duration
		dead     bool
	}{
		{0, time.Second, false}, {3, 8 * time.Second, false}, {8, time.Minute, false}, {9, time.Minute, true},
	} {
		f := &fakeOutbox{attempts: tc.attempts, sendErr: errors.New("offline")}
		d := Dispatcher{Queue: f, Publisher: f}
		outcome, err := d.Next(t.Context())
		if !errors.Is(err, f.sendErr) || outcome != "retry" || f.completed || f.delay != tc.delay || f.dead != tc.dead {
			t.Fatalf("attempt %d: %+v %v", tc.attempts, f, err)
		}
	}
	f := &fakeOutbox{}
	outcome, err := (Dispatcher{Queue: f, Publisher: f}).Next(t.Context())
	if err != nil || outcome != "published" || !f.completed || f.delay != 0 {
		t.Fatal(outcome, err)
	}
}
