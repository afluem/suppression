// Package storetest checks that a suppression.Store meets the contract
// documented on suppression.Store. Call Run from a test of your store:
//
//	func TestStore(t *testing.T) {
//		storetest.Run(t, func(t *testing.T) suppression.Store {
//			return newTestStore(t) // empty, isolated from other subtests
//		})
//	}
//
// newStore must return an empty store for each subtest.
package storetest

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/afluem/suppression"
)

var base = time.Date(2026, 1, 2, 3, 4, 5, 6_000_000, time.UTC)

func record(tenant, recipient, topic string, reason suppression.Reason) suppression.Record {
	return suppression.Record{
		Tenant:     tenant,
		Recipient:  recipient,
		Topic:      topic,
		Reason:     reason,
		OccurredAt: base,
		CreatedAt:  base,
		UpdatedAt:  base,
		Source:     "storetest",
	}
}

// Run runs the contract checks against stores returned by newStore.
func Run(t *testing.T, newStore func(t *testing.T) suppression.Store) {
	t.Helper()
	ctx := context.Background()

	t.Run("GetMissingIsNotFound", func(t *testing.T) {
		s := newStore(t)
		_, err := s.Get(ctx, record("a", "x@example.com", "t", suppression.ReasonManual).Key())
		if !errors.Is(err, suppression.ErrNotFound) {
			t.Fatalf("Get on an empty store: %v, want ErrNotFound", err)
		}
	})

	t.Run("PutCreatesAndVersions", func(t *testing.T) {
		s := newStore(t)
		r := record("a", "x@example.com", "t", suppression.ReasonManual)
		r.ExpiresAt = base.Add(time.Hour)
		if err := s.Put(ctx, r, 0); err != nil {
			t.Fatalf("Put version 0: %v", err)
		}
		got, err := s.Get(ctx, r.Key())
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		if got.Version != 1 {
			t.Fatalf("Version after create = %d, want 1", got.Version)
		}
		want := r
		want.Version = 1
		if !same(got, want) {
			t.Fatalf("Get returned %+v, want %+v", got, want)
		}
		if err := s.Put(ctx, r, 0); !errors.Is(err, suppression.ErrConflict) {
			t.Fatalf("second Put with version 0: %v, want ErrConflict", err)
		}
		r.Source = "updated"
		if err := s.Put(ctx, r, 1); err != nil {
			t.Fatalf("Put version 1: %v", err)
		}
		if err := s.Put(ctx, r, 1); !errors.Is(err, suppression.ErrConflict) {
			t.Fatalf("stale Put version 1: %v, want ErrConflict", err)
		}
		got, _ = s.Get(ctx, r.Key())
		if got.Version != 2 || got.Source != "updated" {
			t.Fatalf("after update: version %d source %q, want 2 %q", got.Version, got.Source, "updated")
		}
	})

	t.Run("PutOnMissingKeyWithVersionConflicts", func(t *testing.T) {
		s := newStore(t)
		r := record("a", "x@example.com", "t", suppression.ReasonManual)
		if err := s.Put(ctx, r, 3); !errors.Is(err, suppression.ErrConflict) {
			t.Fatalf("Put version 3 on a missing key: %v, want ErrConflict", err)
		}
		if _, err := s.Get(ctx, r.Key()); !errors.Is(err, suppression.ErrNotFound) {
			t.Fatalf("a failed Put stored a record: %v", err)
		}
	})

	t.Run("KeysAreIndependent", func(t *testing.T) {
		s := newStore(t)
		recs := []suppression.Record{
			record("a", "x@example.com", "t", suppression.ReasonManual),
			record("a", "x@example.com", "t", suppression.ReasonComplaint),
			record("a", "x@example.com", "u", suppression.ReasonManual),
			record("b", "x@example.com", "t", suppression.ReasonManual),
			record("a", "X@example.com", "t", suppression.ReasonManual),
		}
		for _, r := range recs {
			if err := s.Put(ctx, r, 0); err != nil {
				t.Fatalf("Put %v: %v", r.Key(), err)
			}
		}
		for _, r := range recs {
			got, err := s.Get(ctx, r.Key())
			if err != nil || got.Key() != r.Key() || got.Version != 1 {
				t.Fatalf("Get %v: %+v, %v", r.Key(), got, err)
			}
		}
	})

	t.Run("FindFiltersByRecipientAndTenant", func(t *testing.T) {
		s := newStore(t)
		g := record(suppression.Global, "x@example.com", suppression.AllMail, suppression.ReasonHardBounce)
		a := record("a", "x@example.com", "t", suppression.ReasonManual)
		a.RevokedAt = base.Add(time.Minute)
		b := record("b", "x@example.com", "t", suppression.ReasonManual)
		other := record("a", "y@example.com", "t", suppression.ReasonManual)
		upper := record("a", "X@example.com", "t", suppression.ReasonManual)
		for _, r := range []suppression.Record{g, a, b, other, upper} {
			if err := s.Put(ctx, r, 0); err != nil {
				t.Fatalf("Put: %v", err)
			}
		}
		got, err := s.Find(ctx, "x@example.com", []string{"a", suppression.Global})
		if err != nil {
			t.Fatalf("Find: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("Find returned %d records, want 2 (tenant a, revoked, and Global): %+v", len(got), got)
		}
		seen := map[string]bool{}
		for _, r := range got {
			if r.Recipient != "x@example.com" {
				t.Fatalf("Find returned recipient %q", r.Recipient)
			}
			seen[r.Tenant] = true
		}
		if !seen["a"] || !seen[suppression.Global] {
			t.Fatalf("Find returned tenants %v, want a and Global", seen)
		}
		none, err := s.Find(ctx, "nobody@example.com", []string{"a"})
		if err != nil || len(none) != 0 {
			t.Fatalf("Find for an unknown recipient: %v, %v; want no records and nil", none, err)
		}
	})

	t.Run("DeleteRemovesOneTenant", func(t *testing.T) {
		s := newStore(t)
		for _, r := range []suppression.Record{
			record("a", "x@example.com", "t", suppression.ReasonManual),
			record("a", "x@example.com", "u", suppression.ReasonComplaint),
			record("b", "x@example.com", "t", suppression.ReasonManual),
			record("a", "y@example.com", "t", suppression.ReasonManual),
		} {
			if err := s.Put(ctx, r, 0); err != nil {
				t.Fatalf("Put: %v", err)
			}
		}
		n, err := s.Delete(ctx, "a", "x@example.com")
		if err != nil || n != 2 {
			t.Fatalf("Delete = %d, %v; want 2, nil", n, err)
		}
		left, _ := s.Find(ctx, "x@example.com", []string{"a", "b"})
		if len(left) != 1 || left[0].Tenant != "b" {
			t.Fatalf("after Delete: %+v, want only tenant b", left)
		}
		if y, _ := s.Find(ctx, "y@example.com", []string{"a"}); len(y) != 1 {
			t.Fatalf("Delete removed another recipient's record")
		}
		if n, err := s.Delete(ctx, "a", "x@example.com"); err != nil || n != 0 {
			t.Fatalf("second Delete = %d, %v; want 0, nil", n, err)
		}
	})

	t.Run("TimesRoundTripInUTCMilliseconds", func(t *testing.T) {
		s := newStore(t)
		r := record("a", "x@example.com", "t", suppression.ReasonManual)
		r.ExpiresAt = time.Date(2030, 12, 31, 23, 59, 59, 999_000_000, time.UTC)
		r.RevokedAt = base.Add(1500 * time.Millisecond)
		if err := s.Put(ctx, r, 0); err != nil {
			t.Fatalf("Put: %v", err)
		}
		got, err := s.Get(ctx, r.Key())
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		for name, pair := range map[string][2]time.Time{
			"OccurredAt": {got.OccurredAt, r.OccurredAt},
			"ExpiresAt":  {got.ExpiresAt, r.ExpiresAt},
			"RevokedAt":  {got.RevokedAt, r.RevokedAt},
			"CreatedAt":  {got.CreatedAt, r.CreatedAt},
			"UpdatedAt":  {got.UpdatedAt, r.UpdatedAt},
		} {
			if !pair[0].Equal(pair[1]) || pair[0].Location() != time.UTC {
				t.Fatalf("%s = %v, want %v in UTC", name, pair[0], pair[1])
			}
		}
		z := record("a", "z@example.com", "t", suppression.ReasonManual)
		if err := s.Put(ctx, z, 0); err != nil {
			t.Fatalf("Put: %v", err)
		}
		got, _ = s.Get(ctx, z.Key())
		if !got.ExpiresAt.IsZero() || !got.RevokedAt.IsZero() {
			t.Fatalf("zero times came back as ExpiresAt %v RevokedAt %v", got.ExpiresAt, got.RevokedAt)
		}
	})

	t.Run("ConcurrentPutsWithOneVersionHaveOneWinner", func(t *testing.T) {
		s := newStore(t)
		r := record("a", "x@example.com", "t", suppression.ReasonManual)
		if err := s.Put(ctx, r, 0); err != nil {
			t.Fatalf("Put: %v", err)
		}
		const writers = 16
		var wins, conflicts atomic.Int32
		var wg sync.WaitGroup
		for i := range writers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				w := r
				w.Source = string(rune('a' + i))
				switch err := s.Put(ctx, w, 1); {
				case err == nil:
					wins.Add(1)
				case errors.Is(err, suppression.ErrConflict):
					conflicts.Add(1)
				default:
					t.Errorf("Put: %v", err)
				}
			}()
		}
		wg.Wait()
		if wins.Load() != 1 || conflicts.Load() != writers-1 {
			t.Fatalf("%d writers with version 1: %d won, %d conflicted; want 1 and %d", writers, wins.Load(), conflicts.Load(), writers-1)
		}
		got, _ := s.Get(ctx, r.Key())
		if got.Version != 2 {
			t.Fatalf("Version = %d, want 2", got.Version)
		}
	})

	t.Run("DoneContextFails", func(t *testing.T) {
		s := newStore(t)
		done, cancel := context.WithCancel(ctx)
		cancel()
		r := record("a", "x@example.com", "t", suppression.ReasonManual)
		if _, err := s.Find(done, r.Recipient, []string{"a"}); !errors.Is(err, context.Canceled) {
			t.Errorf("Find with a cancelled context: %v, want context.Canceled", err)
		}
		if _, err := s.Get(done, r.Key()); !errors.Is(err, context.Canceled) {
			t.Errorf("Get with a cancelled context: %v, want context.Canceled", err)
		}
		if err := s.Put(done, r, 0); !errors.Is(err, context.Canceled) {
			t.Errorf("Put with a cancelled context: %v, want context.Canceled", err)
		}
		if _, err := s.Delete(done, "a", r.Recipient); !errors.Is(err, context.Canceled) {
			t.Errorf("Delete with a cancelled context: %v, want context.Canceled", err)
		}
	})
}

func same(a, b suppression.Record) bool {
	return a.Key() == b.Key() && a.Source == b.Source && a.Version == b.Version &&
		a.OccurredAt.Equal(b.OccurredAt) && a.ExpiresAt.Equal(b.ExpiresAt) &&
		a.RevokedAt.Equal(b.RevokedAt) && a.CreatedAt.Equal(b.CreatedAt) && a.UpdatedAt.Equal(b.UpdatedAt)
}
