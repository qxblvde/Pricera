package application

import (
	"context"
	"errors"
	"sync"

	"github.com/google/uuid"
)

type Result struct {
	ID    string
	Error string
}

func validateIDs(ids []string) error {
	if len(ids) < 1 || len(ids) > 1000 {
		return ErrBatchSize
	}
	for _, id := range ids {
		if uuid.Validate(id) != nil {
			return ErrInvalid
		}
	}
	return nil
}

func (s *Service) Batch(ctx context.Context, ids []string) ([]Result, error) {
	if err := validateIDs(ids); err != nil {
		return nil, err
	}
	results := make([]Result, len(ids))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(8, len(ids)) {
		wg.Go(func() {
			for i := range jobs {
				if ctx.Err() != nil {
					return
				}
				select {
				case s.batchSlots <- struct{}{}:
				case <-ctx.Done():
					return
				}
				_, err := s.Recalculate(ctx, ids[i], "batch")
				<-s.batchSlots
				results[i].ID = ids[i]
				if errors.Is(err, ErrNotFound) {
					results[i].Error = "not found"
				} else if err != nil {
					results[i].Error = "recalculation failed"
				}
			}
		})
	}
dispatch:
	for i := range ids {
		select {
		case jobs <- i:
		case <-ctx.Done():
			break dispatch
		}
	}
	close(jobs)
	wg.Wait()
	return results, ctx.Err()
}
