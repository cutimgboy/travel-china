package app

import (
	"context"
	"testing"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
	"github.com/google/uuid"
)

func TestBootstrapHashesBeforeOpeningStoreTransaction(t *testing.T) {
	store := &bootstrapStoreStub{}
	hasher := &bootstrapHasherStub{hash: "safe-phc"}
	service, err := NewBootstrap(store, hasher, func() time.Time { return time.Date(2026, 8, 12, 0, 0, 0, 0, time.UTC) }, uuid.New)
	if err != nil {
		t.Fatal(err)
	}
	passwordValue, _ := secret.NewPassword("a valid bootstrap password")
	_, err = service.Run(context.Background(), BootstrapCommand{Email: "ROOT@EXAMPLE.COM", DisplayName: "Root", Password: passwordValue})
	if err != nil {
		t.Fatal(err)
	}
	if hasher.calls != 1 || store.input.PasswordHash != "safe-phc" || store.input.EmailNormalized != "root@example.com" {
		t.Fatalf("hasher/store = %#v %#v", hasher, store.input)
	}
}

type bootstrapHasherStub struct {
	hash  string
	calls int
}

func (h *bootstrapHasherStub) Hash(string) (string, error) { h.calls++; return h.hash, nil }

type bootstrapStoreStub struct{ input BootstrapInput }

func (s *bootstrapStoreStub) Bootstrap(_ context.Context, in BootstrapInput) (AdminView, error) {
	s.input = in
	return AdminView{ID: in.AdminID, Email: in.Email, DisplayName: in.DisplayName, Version: 1}, nil
}
