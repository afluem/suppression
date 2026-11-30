package memory_test

import (
	"testing"
	"time"

	"github.com/afluem/suppression"
	"github.com/afluem/suppression/memory"
	"github.com/afluem/suppression/storetest"
)

func TestContract(t *testing.T) {
	storetest.Run(t, func(t *testing.T) suppression.Store { return memory.New() })
}

func TestPurge(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	s := memory.New()
	l, err := suppression.New(suppression.Config{Store: s, Now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	for _, r := range []suppression.Record{
		{Tenant: "a", Recipient: "x@example.com", Topic: "t", Reason: suppression.ReasonManual},
		{Tenant: "a", Recipient: "x@example.com", Topic: "t", Reason: suppression.ReasonSoftBounce, ExpiresAt: now.Add(time.Hour)},
		{Tenant: "a", Recipient: "y@example.com", Topic: "t", Reason: suppression.ReasonUnsubscribe},
	} {
		if _, err := l.Suppress(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := l.Revoke(ctx, suppression.Key{Tenant: "a", Recipient: "y@example.com", Topic: "t", Reason: suppression.ReasonUnsubscribe}); err != nil {
		t.Fatal(err)
	}
	if n := s.Purge(now); n != 0 || s.Len() != 3 {
		t.Fatalf("Purge(now) = %d, Len %d; want 0, 3", n, s.Len())
	}
	if n := s.Purge(now.Add(time.Hour)); n != 2 || s.Len() != 1 {
		t.Fatalf("Purge(now+1h) = %d, Len %d; want 2, 1", n, s.Len())
	}
}
