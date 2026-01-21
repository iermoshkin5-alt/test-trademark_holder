package vectormemory

import (
	"context"
	"errors"
	"time"
)

type VectorMemory struct {
	Memory int `json:"memory"`
}

func (v VectorMemory) GetContextTimeout(ctx context.Context) (VectorMemory, error) {
	select {
	case <-time.After(3 * time.Second):
		return v, nil
	case <-ctx.Done():
		return v, ctx.Err()
	}
}

func (v VectorMemory) GetContextError(ctx context.Context) (VectorMemory, error) {
	select {
	case <-time.After(time.Microsecond):
		return v, errors.New("error")
	case <-ctx.Done():
		return v, ctx.Err()
	}
}

func (v VectorMemory) GetContextDone(ctx context.Context) (VectorMemory, error) {
	select {
	case <-time.After(time.Microsecond):
		return v, nil
	case <-ctx.Done():
		return v, ctx.Err()
	}
}
