package userservice

import (
	"context"
	"errors"
	"time"
)

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func (u User) GetUserDone(ctx context.Context) (User, error) {
	select {
	case <-time.After(10 * time.Millisecond):
		return u, nil
	case <-ctx.Done():
		return u, ctx.Err()
	}
}

func (u User) GetUserError(ctx context.Context) (User, error) {
	select {
	case <-time.After(10 * time.Millisecond):
		return u, errors.New("error")
	case <-ctx.Done():
		return u, ctx.Err()
	}
}
