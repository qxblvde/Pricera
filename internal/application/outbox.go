package application

import (
	"context"
	"errors"
	"time"
)

type Envelope struct {
	ID, ClaimID string
	Payload     []byte
	Attempts    int
}

type Queue interface {
	Claim(context.Context) (Envelope, error)
	Complete(context.Context, Envelope) error
	Fail(context.Context, Envelope, string, time.Duration, bool) error
	Counts(context.Context) (pending, dead int64, err error)
}

type Publisher interface {
	Publish(context.Context, []byte) error
}

type Dispatcher struct {
	Queue     Queue
	Publisher Publisher
}

type Dispatch interface {
	Next(context.Context) (string, error)
	Counts(context.Context) (int64, int64, error)
}

func (d Dispatcher) Counts(ctx context.Context) (int64, int64, error) { return d.Queue.Counts(ctx) }

// Next publishes one leased message. Losing the lease may cause redelivery.
func (d Dispatcher) Next(ctx context.Context) (string, error) {
	msg, err := d.Queue.Claim(ctx)
	if err != nil {
		return "", err
	}
	send, cancel := context.WithTimeout(ctx, 10*time.Second)
	err = d.Publisher.Publish(send, msg.Payload)
	cancel()
	if err != nil {
		delay := min(time.Second<<min(msg.Attempts, 6), time.Minute)
		updateErr := d.Queue.Fail(ctx, msg, err.Error(), delay, msg.Attempts+1 >= 10)
		return "retry", errors.Join(err, updateErr)
	}
	if err = d.Queue.Complete(ctx, msg); err != nil {
		return "", err
	}
	return "published", nil
}
