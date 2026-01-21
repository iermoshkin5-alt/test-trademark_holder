package permissionsservice

import (
	"context"
	"errors"
	"time"
)

type Permissions struct {
	Access bool `json:"access"`
}

func (p Permissions) CheckAccessDone(ctx context.Context) (Permissions, error) {
	select {
	case <-time.After(50 * time.Millisecond):
		return p, nil
	case <-ctx.Done():
		return p, ctx.Err()
	}
}

func (p Permissions) CheckAccessError(ctx context.Context) (Permissions, error) {
	select {
	case <-time.After(50 * time.Millisecond):
		return p, errors.New("error")
	case <-ctx.Done():
		return p, ctx.Err()
	}
}
