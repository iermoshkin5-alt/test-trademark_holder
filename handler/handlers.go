package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	permissionsservice "test_trademark_holder/mock/permissions_service"
	userservice "test_trademark_holder/mock/user_service"
	vectormemory "test_trademark_holder/mock/vector_memory"
	"time"

	"golang.org/x/sync/errgroup"
)

type handler struct {
	permissions  permissionsservice.Permissions
	user         userservice.User
	vectorMemory vectormemory.VectorMemory
}

type GetReportChatResponse struct {
	Permissions  permissionsservice.Permissions `json:"permission"`
	User         userservice.User               `json:"user"`
	VectorMemory vectormemory.VectorMemory      `json:"vector_memory"`
}

func NewHandler() handler {
	return handler{
		permissions:  permissionsservice.Permissions{true},
		user:         userservice.User{Name: "Васька", Age: 34},
		vectorMemory: vectormemory.VectorMemory{100500},
	}
}

func (h handler) GetReportChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.NotFound(w, nil)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	// time.Sleep(180 * time.Millisecond)
	g, ctx := errgroup.WithContext(ctx)

	response := GetReportChatResponse{}

	g.Go(func() error {
		vectorMemory, err := h.vectorMemory.GetContextDone(ctx)
		// vectorMemory, err := h.vectorMemory.GetContextTimeout(ctx)
		// vectorMemory, err := h.vectorMemory.GetContextError(ctx)
		if err != nil {
			log.Println("fail get vectorMemory:", ctx.Err())
			return nil
		}

		response.VectorMemory = vectorMemory
		return nil
	})

	g.Go(func() error {
		var err error
		permissions, err := h.permissions.CheckAccessDone(ctx)
		// permissions, err := h.permissions.CheckAccessError(ctx)
		if err != nil {
			return err
		}

		response.Permissions = permissions
		return nil
	})

	g.Go(func() error {
		var err error
		user, err := h.user.GetUserDone(ctx)
		// user, err := h.user.GetUserError(ctx)
		if err != nil {
			return err
		}

		response.User = user
		return nil
	})

	if err := g.Wait(); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	resp, err := json.Marshal(response)
	if err != nil {
		return
	}

	w.Write(resp)
}
