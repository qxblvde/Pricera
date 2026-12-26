package application

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestBatchRejectsBeforeDispatch(t *testing.T) {
	service := New(nil, nil, nil)
	for _, ids := range [][]string{nil, {uuid.NewString(), "invalid"}, make([]string, 1001)} {
		if _, err := service.Batch(t.Context(), ids); !errors.Is(err, ErrInvalid) {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := service.Batch(ctx, []string{uuid.NewString()}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
